// Package payroll keeps salaries, works out each month's pay and gives out payslips.
package payroll

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/pdf"
	"github.com/sandilya27/sms/api/internal/people"
)

type SalaryRow struct {
	ID         uuid.UUID `json:"id" doc:"The employee"`
	Name       string    `json:"name"`
	EmployeeNo string    `json:"employeeNo"`
	JobTitle   string    `json:"jobTitle"`
	Since      string    `json:"since" doc:"YYYY-MM. Empty when no salary is set"`
	Earned     int64     `json:"earned"`
	Deducted   int64     `json:"deducted"`
}
type Salary struct {
	Since string    `json:"since" doc:"The first month it is paid, YYYY-MM"`
	Lines []PayLine `json:"lines" nullable:"false" minItems:"1" maxItems:"20"`
}
type PayrollRun struct {
	ID            uuid.UUID `json:"id"`
	Month         string    `json:"month" doc:"YYYY-MM"`
	Status        string    `json:"status" enum:"draft,submitted,approved"`
	PaidOn        string    `json:"paidOn"`
	People        int64     `json:"people"`
	Earned        int64     `json:"earned"`
	Deducted      int64     `json:"deducted"`
	Net           int64     `json:"net"`
	SubmittedByMe bool      `json:"submittedByMe"`
}
type PayslipRow struct {
	ID         uuid.UUID `json:"id"`
	EmployeeID uuid.UUID `json:"employeeId"`
	Name       string    `json:"name"`
	EmployeeNo string    `json:"employeeNo"`
	JobTitle   string    `json:"jobTitle"`
	UnpaidDays float64   `json:"unpaidDays"`
	Earned     int64     `json:"earned"`
	Deducted   int64     `json:"deducted"`
	Net        int64     `json:"net"`
	Before     int64     `json:"before" doc:"Take-home pay the month before, or 0"`
	HasExtras  bool      `json:"hasExtras" doc:"Has lines for this month only"`
}
type PayrollPerson struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type PayrollMonth struct {
	ID            uuid.UUID       `json:"id"`
	Month         string          `json:"month"`
	Days          int32           `json:"days"`
	Status        string          `json:"status" enum:"draft,submitted,approved"`
	Note          string          `json:"note" doc:"Why it was sent back"`
	SubmittedBy   string          `json:"submittedBy"`
	SubmittedByMe bool            `json:"submittedByMe"`
	ApprovedBy    string          `json:"approvedBy"`
	ApprovedAt    *time.Time      `json:"approvedAt"`
	PaidOn        string          `json:"paidOn"`
	Payslips      []PayslipRow    `json:"payslips" nullable:"false"`
	NoSalary      []PayrollPerson `json:"noSalary" nullable:"false" doc:"Worked in the month but have no salary set"`
}
type PayslipLine struct {
	PayLine
	Extra bool `json:"extra" doc:"For this month only"`
}
type Payslip struct {
	ID         uuid.UUID     `json:"id"`
	RunID      uuid.UUID     `json:"runId"`
	EmployeeID uuid.UUID     `json:"employeeId"`
	Status     string        `json:"status" enum:"draft,submitted,approved"`
	Month      string        `json:"month"`
	Days       int32         `json:"days"`
	PaidOn     string        `json:"paidOn"`
	Name       string        `json:"name"`
	EmployeeNo string        `json:"employeeNo"`
	JobTitle   string        `json:"jobTitle"`
	UnpaidDays float64       `json:"unpaidDays"`
	DaysByHand bool          `json:"daysByHand" doc:"Typed by the office, so attendance doesn't change it"`
	Lines      []PayslipLine `json:"lines" nullable:"false"`
	Earned     int64         `json:"earned"`
	Deducted   int64         `json:"deducted"`
	Net        int64         `json:"net"`
	Mine       bool          `json:"mine"`
}
type PayslipSummary struct {
	ID       uuid.UUID `json:"id"`
	Month    string    `json:"month"`
	PaidOn   string    `json:"paidOn"`
	Earned   int64     `json:"earned"`
	Deducted int64     `json:"deducted"`
	Net      int64     `json:"net"`
}

func Routes(r httpapi.Router) {
	salaryRoutes(r)
	runRoutes(r)
	payslipRoutes(r)
}

// firstOf turns 2026-10 into 2026-10-01, or returns "" if it isn't a sensible month.
func firstOf(month string) string {
	t, err := time.Parse("2006-01", month)
	if err != nil || t.Year() < 2000 || t.Year() > 2100 {
		return ""
	}
	return t.Format(time.DateOnly)
}

func monthName(month string) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}
	return t.Format("January 2006")
}

// checkLines tidies the names and refuses the same name twice.
func checkLines(lines []PayLine) error {
	seen := map[string]bool{}
	for i := range lines {
		lines[i].Name = strings.TrimSpace(lines[i].Name)
		key := lines[i].Kind + strings.ToLower(lines[i].Name)
		if seen[key] {
			return httpapi.Invalid(map[string]string{"lines": "can't have the same name twice: " + lines[i].Name})
		}
		seen[key] = true
	}
	return nil
}

// refresh works a draft out again from salaries, attendance and leave. What the office typed stays.
func refresh(ctx context.Context, q *sqlc.Queries, run uuid.UUID) error {
	for _, step := range []func(context.Context, uuid.UUID) error{q.DropPayslips, q.AddPayslips, q.CountUnpaidDays, q.DropSalaryPayLines, q.AddSalaryPayLines} {
		if err := step(ctx, run); err != nil {
			return err
		}
	}
	return nil
}

func notMine(ctx context.Context, q *sqlc.Queries, employee uuid.UUID) error {
	if mine, err := q.IsMyRecord(ctx, employee); err != nil {
		return err
	} else if mine {
		return huma.Error403Forbidden("You can't change your own pay. Ask someone else who runs payroll.")
	}
	return nil
}

// SetSalary saves what someone earns from a month on. Approved months never change.
func SetSalary(ctx context.Context, q *sqlc.Queries, school, employee uuid.UUID, s Salary) error {
	from := firstOf(s.Since)
	if from == "" {
		return httpapi.Invalid(map[string]string{"since": "must be a month"})
	}
	if err := checkLines(s.Lines); err != nil {
		return err
	}
	var net int64
	for _, l := range s.Lines {
		if l.Kind == "earning" {
			net += l.Amount
		} else {
			net -= l.Amount
		}
	}
	if net < 0 {
		return httpapi.Invalid(map[string]string{"lines": "can't take away more than they pay"})
	}
	if err := notMine(ctx, q, employee); err != nil {
		return err
	}
	id, err := q.SaveSalary(ctx, sqlc.SaveSalaryParams{SchoolID: school, EmployeeID: employee, StartsOn: from})
	if err != nil {
		return err
	}
	if err := q.DropSalaryLines(ctx, id); err != nil {
		return err
	}
	for i, l := range s.Lines {
		if err := q.SaveSalaryLine(ctx, sqlc.SaveSalaryLineParams{SchoolID: school, StructureID: id, Position: int32(i), Kind: l.Kind, Name: l.Name, Amount: l.Amount}); err != nil {
			return err
		}
	}
	runs, err := q.ListOpenRuns(ctx, from)
	for _, run := range runs {
		if err := refresh(ctx, q, run); err != nil {
			return err
		}
	}
	return err
}

func salaryRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/salaries", Permission: "payroll:report", Summary: "What everyone at the school earns now"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[SalaryRow], error) {
			rows, err := sqlc.New(req.Tx).ListSalaries(ctx, people.Today())
			out := []SalaryRow{}
			for _, s := range rows {
				out = append(out, SalaryRow(s))
			}
			return &httpapi.List[SalaryRow]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/employees/{id}/salary", Permission: "payroll:report", Summary: "Someone's salary now and before, newest first"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.List[Salary], error) {
			rows, err := sqlc.New(req.Tx).ListSalaryHistory(ctx, in.ID)
			out := []Salary{}
			for _, l := range rows {
				if len(out) == 0 || out[len(out)-1].Since != l.Since {
					out = append(out, Salary{Since: l.Since})
				}
				last := &out[len(out)-1]
				last.Lines = append(last.Lines, PayLine{l.Kind, l.Name, l.Amount})
			}
			return &httpapi.List[Salary]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/employees/{id}/salary", Permission: "payroll:manage", Summary: "Set what someone earns from a month on. Months still being prepared follow it", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body Salary
		}) (*httpapi.None, error) {
			return nil, SetSalary(ctx, sqlc.New(req.Tx), req.School, in.ID, in.Body)
		})
}

// Start opens a month and fills it in.
func Start(ctx context.Context, q *sqlc.Queries, school uuid.UUID, month string) (uuid.UUID, error) {
	first := firstOf(month)
	if first == "" || first > people.Today() {
		return uuid.Nil, httpapi.Invalid(map[string]string{"month": "must be this month or an earlier one"})
	}
	id, err := q.CreateRun(ctx, sqlc.CreateRunParams{SchoolID: school, Month: first})
	if err != nil {
		return id, err
	}
	return id, refresh(ctx, q, id)
}

// Submit hands a finished draft to someone else to approve.
func Submit(ctx context.Context, q *sqlc.Queries, run uuid.UUID) error {
	r, err := q.LockRun(ctx, run)
	if err != nil {
		return err
	}
	if r.Status != "draft" {
		return huma.Error409Conflict("This month was already sent for approval.")
	}
	slips, err := q.ListPayslips(ctx, run)
	if err != nil {
		return err
	}
	if len(slips) == 0 {
		return huma.Error409Conflict("Nobody has a salary for this month yet. Set salaries first.")
	}
	for _, s := range slips {
		if s.Net < 0 {
			return huma.Error409Conflict(s.Name + "'s deductions are more than their pay. Correct that first.")
		}
	}
	if err := q.SetRunStatus(ctx, sqlc.SetRunStatusParams{ID: run, Status: "submitted"}); err != nil {
		return err
	}
	return q.NotifyPayrollSubmitted(ctx, run)
}

// Approve closes a month for good and gives everyone their payslip.
func Approve(ctx context.Context, q *sqlc.Queries, school, me, run uuid.UUID) error {
	r, err := q.LockRun(ctx, run)
	if err != nil {
		return err
	}
	if r.Status != "submitted" {
		return huma.Error409Conflict("This month isn't waiting for approval.")
	}
	if r.SubmittedBy == nil || *r.SubmittedBy == me {
		return huma.Error403Forbidden("Someone else must approve what you prepared.")
	}
	s, err := q.GetSchool(ctx, school)
	if err != nil {
		return err
	}
	address := strings.Join(slices.DeleteFunc([]string{s.Address, s.City, s.State, s.Pin}, func(v string) bool { return v == "" }), ", ")
	slips, err := q.ListPayslips(ctx, run)
	if err != nil {
		return err
	}
	month, _ := time.Parse("2006-01", r.Month)
	for _, p := range slips {
		slip := Slip{School: s.Name, Address: address, Month: r.Month, Name: p.Name, EmployeeNo: p.EmployeeNo, JobTitle: p.JobTitle,
			Days: int32(month.AddDate(0, 1, -1).Day()), UnpaidDays: p.UnpaidDays, Lines: []PayLine{}, Earned: p.Earned, Deducted: p.Deducted, Net: p.Net}
		lines, err := q.ListPayslipLines(ctx, p.ID)
		if err != nil {
			return err
		}
		for _, l := range lines {
			if l.Amount > 0 {
				slip.Lines = append(slip.Lines, PayLine{l.Kind, l.Name, l.Amount})
			}
		}
		saved, err := json.Marshal(slip)
		if err != nil {
			return err
		}
		if err := q.SetSlip(ctx, sqlc.SetSlipParams{ID: p.ID, Slip: saved}); err != nil {
			return err
		}
	}
	if err := q.SetRunStatus(ctx, sqlc.SetRunStatusParams{ID: run, Status: "approved"}); err != nil {
		return err
	}
	if err := q.WithdrawNotifications(ctx, "payroll:"+run.String()); err != nil {
		return err
	}
	return q.NotifyPayslips(ctx, run)
}

func runRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payroll-runs", Permission: "payroll:report", Summary: "Each month's payroll, newest first"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[PayrollRun], error) {
			rows, err := sqlc.New(req.Tx).ListRuns(ctx)
			out := []PayrollRun{}
			for _, p := range rows {
				out = append(out, PayrollRun(p))
			}
			return &httpapi.List[PayrollRun]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payroll-runs", Permission: "payroll:manage", Summary: "Start a month and work out everyone's pay", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Month string `json:"month" doc:"YYYY-MM"`
			}
		}) (*httpapi.One[people.Created], error) {
			id, err := Start(ctx, sqlc.New(req.Tx), req.School, in.Body.Month)
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payroll-runs/{id}", Permission: "payroll:report", Summary: "One month, with everyone's pay"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[PayrollMonth], error) {
			q := sqlc.New(req.Tx)
			m, err := q.GetRun(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := PayrollMonth{ID: m.ID, Month: m.Month, Days: m.Days, Status: m.Status, Note: m.Note, SubmittedBy: m.SubmittedBy, SubmittedByMe: m.SubmittedByMe,
				ApprovedBy: m.ApprovedBy, ApprovedAt: m.ApprovedAt, PaidOn: m.PaidOn, Payslips: []PayslipRow{}, NoSalary: []PayrollPerson{}}
			slips, err := q.ListPayslips(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			for _, p := range slips {
				out.Payslips = append(out.Payslips, PayslipRow(p))
			}
			if m.Status == "approved" {
				return &httpapi.One[PayrollMonth]{Body: out}, nil
			}
			missing, err := q.ListWithoutSalary(ctx, in.ID)
			for _, p := range missing {
				out.NoSalary = append(out.NoSalary, PayrollPerson(p))
			}
			return &httpapi.One[PayrollMonth]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payroll-runs/{id}/refresh", Permission: "payroll:manage", Summary: "Work a draft out again from salaries, attendance and leave", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if err := lockDraft(ctx, q, in.ID); err != nil {
				return nil, err
			}
			return nil, refresh(ctx, q, in.ID)
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/payroll-runs/{id}", Permission: "payroll:manage", Summary: "Remove a draft month", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if err := lockDraft(ctx, q, in.ID); err != nil {
				return nil, err
			}
			return httpapi.Changed(q.DeleteRun(ctx, in.ID))
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payroll-runs/{id}/submit", Permission: "payroll:manage", Summary: "Send a month for approval", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return nil, Submit(ctx, sqlc.New(req.Tx), in.ID)
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payroll-runs/{id}/return", Permission: "payroll:manage", Summary: "Open a month again before it is approved", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Note string `json:"note,omitempty" maxLength:"300" doc:"What needs changing"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			run, err := q.LockRun(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if run.Status != "submitted" {
				return nil, huma.Error409Conflict("This month isn't waiting for approval.")
			}
			if (run.SubmittedBy == nil || *run.SubmittedBy != req.Person.UserID) && req.Person.Scope("payroll:approve") == access.None {
				return nil, huma.Error403Forbidden("Only the person who sent it, or a School Admin, can open it again.")
			}
			if err := q.SetRunStatus(ctx, sqlc.SetRunStatusParams{ID: in.ID, Status: "draft", Note: strings.TrimSpace(in.Body.Note)}); err != nil {
				return nil, err
			}
			return nil, q.WithdrawNotifications(ctx, "payroll:"+in.ID.String())
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payroll-runs/{id}/approve", Permission: "payroll:approve", Summary: "Approve a month. It can't change after this, and everyone gets their payslip", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return nil, Approve(ctx, sqlc.New(req.Tx), req.School, req.Person.UserID, in.ID)
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/payroll-runs/{id}/paid", Permission: "payroll:manage", Summary: "Record the day salaries were paid", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				PaidOn string `json:"paidOn"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			run, err := q.LockRun(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if run.Status != "approved" {
				return nil, huma.Error409Conflict("Approve this month first.")
			}
			if _, err := time.Parse(time.DateOnly, in.Body.PaidOn); err != nil || in.Body.PaidOn > people.Today() || in.Body.PaidOn < firstOf(run.Month) {
				return nil, httpapi.Invalid(map[string]string{"paidOn": "must be a day since the month began, and not in the future"})
			}
			return nil, q.SetRunPaid(ctx, sqlc.SetRunPaidParams{ID: in.ID, PaidOn: in.Body.PaidOn})
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payroll-runs/{id}/file", Permission: "payroll:report", Summary: "An approved month as a file for a spreadsheet"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.Sheet, error) {
			q := sqlc.New(req.Tx)
			m, err := q.GetRun(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if m.Status != "approved" {
				return nil, huma.Error409Conflict("Approve this month first.")
			}
			saved, err := q.ListSlips(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			slips := make([]Slip, len(saved))
			for i := range saved {
				if err := json.Unmarshal(saved[i], &slips[i]); err != nil {
					return nil, err
				}
			}
			httpapi.Audit(ctx, r.Pool, req, "export.downloaded", map[string]string{"file": "Payroll", "month": m.Month})
			return httpapi.NewSheet("payroll-"+m.Month, sheetRows(slips))
		})
}

// sheetRows has a column for every earning and deduction anyone has, so it can be added up by column.
func sheetRows(slips []Slip) [][]string {
	type column struct{ kind, name string }
	var columns []column
	for _, kind := range []string{"earning", "deduction"} {
		for _, s := range slips {
			for _, l := range s.Lines {
				if c := (column{kind, l.Name}); l.Kind == kind && !slices.Contains(columns, c) {
					columns = append(columns, c)
				}
			}
		}
	}
	head := []string{"Staff no", "Name", "Job", "Days", "Unpaid days"}
	for _, c := range columns {
		name := c.name
		if c.kind == "deduction" {
			name += " (deduction)"
		}
		head = append(head, httpapi.Cell(name))
	}
	rows := [][]string{append(head, "Total earnings", "Total deductions", "Take-home pay")}
	for _, s := range slips {
		row := []string{httpapi.Cell(s.EmployeeNo), httpapi.Cell(s.Name), httpapi.Cell(s.JobTitle), days(float64(s.Days)), days(s.UnpaidDays)}
		for _, c := range columns {
			var sum int64 // a one-off line may share its name with a salary line
			for _, l := range s.Lines {
				if l.Kind == c.kind && l.Name == c.name {
					sum += l.Amount
				}
			}
			row = append(row, httpapi.Rupees(sum))
		}
		rows = append(rows, append(row, httpapi.Rupees(s.Earned), httpapi.Rupees(s.Deducted), httpapi.Rupees(s.Net)))
	}
	return rows
}

func lockDraft(ctx context.Context, q *sqlc.Queries, run uuid.UUID) error {
	r, err := q.LockRun(ctx, run)
	if err == nil && r.Status != "draft" {
		err = huma.Error409Conflict("This month was sent for approval. Open it again to change it.")
	}
	return err
}

func payslipRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payslips", Permission: "payslips:read", Summary: "Approved payslips: your own, or one person's for those who run payroll"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			EmployeeID string `query:"employeeId" format:"uuid"`
		}) (*httpapi.List[PayslipSummary], error) {
			var who *uuid.UUID
			if in.EmployeeID != "" {
				id, err := uuid.Parse(in.EmployeeID)
				if err != nil || req.Scope < access.School {
					return nil, pgx.ErrNoRows
				}
				who = &id
			}
			rows, err := sqlc.New(req.Tx).ListMyPayslips(ctx, who)
			out := []PayslipSummary{}
			for _, p := range rows {
				out = append(out, PayslipSummary(p))
			}
			return &httpapi.List[PayslipSummary]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payslips/{id}", Permission: "payslips:read", Summary: "One payslip"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Payslip], error) {
			q := sqlc.New(req.Tx)
			p, err := q.GetPayslip(ctx, sqlc.GetPayslipParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			out := Payslip{ID: p.ID, RunID: p.RunID, EmployeeID: p.EmployeeID, Status: p.Status, Month: p.Month, Days: p.Days, PaidOn: p.PaidOn, Name: p.Name, EmployeeNo: p.EmployeeNo,
				JobTitle: p.JobTitle, UnpaidDays: p.UnpaidDays, DaysByHand: p.DaysByHand, Lines: []PayslipLine{}, Earned: p.Earned, Deducted: p.Deducted, Net: p.Net, Mine: p.Mine}
			if p.Slip != nil {
				var s Slip
				if err := json.Unmarshal(p.Slip, &s); err != nil {
					return nil, err
				}
				out.Name, out.EmployeeNo, out.JobTitle = s.Name, s.EmployeeNo, s.JobTitle
			}
			lines, err := q.ListPayslipLines(ctx, in.ID)
			for _, l := range lines {
				out.Lines = append(out.Lines, PayslipLine{PayLine{l.Kind, l.Name, l.Amount}, l.Extra})
			}
			return &httpapi.One[Payslip]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/payslips/{id}", Permission: "payroll:manage", Summary: "Change one person's days and one-off lines for a month", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				UnpaidDays *float64  `json:"unpaidDays" minimum:"0" maximum:"31" doc:"Null counts them from attendance and leave"`
				Extras     []PayLine `json:"extras" nullable:"false" maxItems:"10"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			p, err := q.GetPayslip(ctx, sqlc.GetPayslipParams{ID: in.ID, Scope: int32(access.School)})
			if err != nil {
				return nil, err
			}
			if err := lockDraft(ctx, q, p.RunID); err != nil {
				return nil, err
			}
			if err := notMine(ctx, q, p.EmployeeID); err != nil {
				return nil, err
			}
			if d := in.Body.UnpaidDays; d == nil {
				err = q.UseAttendanceDays(ctx, in.ID)
			} else if *d > float64(p.Days) || *d*2 != math.Trunc(*d*2) {
				err = httpapi.Invalid(map[string]string{"unpaidDays": "must be whole or half days, no more than the month has"})
			} else {
				err = q.SetUnpaidDays(ctx, sqlc.SetUnpaidDaysParams{ID: in.ID, Days: *d})
			}
			if err != nil {
				return nil, err
			}
			if err := checkLines(in.Body.Extras); err != nil {
				return nil, err
			}
			if err := q.DropExtras(ctx, in.ID); err != nil {
				return nil, err
			}
			for i, l := range in.Body.Extras {
				if err := q.AddExtra(ctx, sqlc.AddExtraParams{SchoolID: req.School, PayslipID: in.ID, Position: int32(i), Kind: l.Kind, Name: l.Name, Amount: l.Amount}); err != nil {
					return nil, err
				}
			}
			return nil, refresh(ctx, q, p.RunID)
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payslips/{id}/pdf", Permission: "payslips:read", Summary: "An approved payslip to print"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*pdf.File, error) {
			q := sqlc.New(req.Tx)
			p, err := q.GetPayslip(ctx, sqlc.GetPayslipParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			if p.Slip == nil {
				return nil, huma.Error409Conflict("Payslips can be printed once the month is approved.")
			}
			var s Slip
			if err := json.Unmarshal(p.Slip, &s); err != nil {
				return nil, err
			}
			look, err := q.ReportLook(ctx, req.School)
			if err != nil {
				return nil, err
			}
			doc, err := drawSlip(s, p.PaidOn, look.Colours, look.Logo)
			if err != nil {
				return nil, err
			}
			return doc.File("payslip-" + s.Month)
		})
}
