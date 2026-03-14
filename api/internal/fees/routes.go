// Package fees bills families and records what they pay. All amounts are whole paise.
package fees

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/pdf"
	"github.com/sandilya27/sms/api/internal/people"
)

type FeeRow struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	DueOn     string     `json:"dueOn"`
	IssuedAt  *time.Time `json:"issuedAt" doc:"Null until invoices are sent"`
	Invoices  int64      `json:"invoices"`
	Billed    int64      `json:"billed" doc:"In paise, like every amount"`
	Waived    int64      `json:"waived"`
	Collected int64      `json:"collected" doc:"Payments less refunds"`
	Unpaid    int64      `json:"unpaid"`
}
type ClassAmounts struct {
	ClassID uuid.UUID `json:"classId"`
	Lines   []Line    `json:"lines" nullable:"false"`
}
type Fee struct {
	ID       uuid.UUID      `json:"id"`
	Name     string         `json:"name"`
	YearID   uuid.UUID      `json:"yearId"`
	Year     string         `json:"year"`
	DueOn    string         `json:"dueOn"`
	IssuedAt *time.Time     `json:"issuedAt"`
	Waiting  int64          `json:"waiting" doc:"Students who would get an invoice now"`
	Classes  []ClassAmounts `json:"classes" nullable:"false"`
}
type InvoiceRow struct {
	ID          uuid.UUID  `json:"id"`
	Number      string     `json:"number"`
	Title       string     `json:"title"`
	Student     string     `json:"student"`
	AdmissionNo string     `json:"admissionNo"`
	Section     string     `json:"section"`
	DueOn       string     `json:"dueOn"`
	VoidedAt    *time.Time `json:"voidedAt"`
	Billed      int64      `json:"billed"`
	Waived      int64      `json:"waived"`
	Paid        int64      `json:"paid"`
	Refunded    int64      `json:"refunded"`
	Balance     int64      `json:"balance" doc:"Below zero when too much was paid"`
}
type InvoicePage struct {
	Total    int64        `json:"total"`
	Invoices []InvoiceRow `json:"invoices" nullable:"false"`
}
type StudentInvoice struct {
	ID       uuid.UUID  `json:"id"`
	Number   string     `json:"number"`
	Title    string     `json:"title"`
	DueOn    string     `json:"dueOn"`
	VoidedAt *time.Time `json:"voidedAt"`
	Billed   int64      `json:"billed"`
	Waived   int64      `json:"waived"`
	Paid     int64      `json:"paid"`
	Refunded int64      `json:"refunded"`
	Balance  int64      `json:"balance"`
}
type StudentFees struct {
	ID       uuid.UUID        `json:"id"`
	Name     string           `json:"name"`
	Invoices []StudentInvoice `json:"invoices" nullable:"false"`
}
type PaymentRow struct {
	ID         uuid.UUID `json:"id"`
	Number     string    `json:"number"`
	Amount     int64     `json:"amount"`
	Method     string    `json:"method"`
	Reference  string    `json:"reference"`
	ReceivedOn string    `json:"receivedOn"`
	RecordedBy string    `json:"recordedBy" doc:"Empty when paid online"`
}
type RefundRow struct {
	ID         uuid.UUID `json:"id"`
	PaymentID  uuid.UUID `json:"paymentId"`
	Amount     int64     `json:"amount"`
	Method     string    `json:"method"`
	Reason     string    `json:"reason"`
	RefundedOn string    `json:"refundedOn"`
	RecordedBy string    `json:"recordedBy"`
}
type WaiverRow struct {
	ID          uuid.UUID `json:"id"`
	Amount      int64     `json:"amount"`
	Reason      string    `json:"reason"`
	Status      string    `json:"status" enum:"pending,approved,rejected"`
	RequestedBy string    `json:"requestedBy"`
	DecidedBy   string    `json:"decidedBy"`
	CreatedAt   time.Time `json:"createdAt"`
}
type Invoice struct {
	ID          uuid.UUID    `json:"id"`
	Number      string       `json:"number"`
	StudentID   uuid.UUID    `json:"studentId"`
	Student     string       `json:"student"`
	AdmissionNo string       `json:"admissionNo"`
	FeeID       *uuid.UUID   `json:"feeId"`
	Title       string       `json:"title"`
	Section     string       `json:"section"`
	IssuedOn    string       `json:"issuedOn"`
	DueOn       string       `json:"dueOn"`
	VoidedAt    *time.Time   `json:"voidedAt"`
	VoidReason  string       `json:"voidReason"`
	Billed      int64        `json:"billed"`
	Waived      int64        `json:"waived"`
	Paid        int64        `json:"paid"`
	Refunded    int64        `json:"refunded"`
	Balance     int64        `json:"balance"`
	Lines       []Line       `json:"lines" nullable:"false"`
	Payments    []PaymentRow `json:"payments" nullable:"false"`
	Refunds     []RefundRow  `json:"refunds" nullable:"false"`
	Waivers     []WaiverRow  `json:"waivers" nullable:"false"`
	Online      bool         `json:"online" doc:"The school takes online payments"`
}
type PendingWaiver struct {
	ID          uuid.UUID `json:"id"`
	Amount      int64     `json:"amount"`
	Reason      string    `json:"reason"`
	RequestedBy string    `json:"requestedBy"`
	CreatedAt   time.Time `json:"createdAt"`
	InvoiceID   uuid.UUID `json:"invoiceId"`
	Number      string    `json:"number"`
	Title       string    `json:"title"`
	Section     string    `json:"section"`
	Student     string    `json:"student"`
	Balance     int64     `json:"balance"`
	Yours       bool      `json:"yours" doc:"You may decide it: you didn't ask for it, and it isn't for your child"`
}
type Overdue struct {
	StudentID   uuid.UUID `json:"studentId"`
	Name        string    `json:"name"`
	AdmissionNo string    `json:"admissionNo"`
	HasLeft     bool      `json:"hasLeft"`
	Section     string    `json:"section"`
	Guardian    string    `json:"guardian"`
	Phone       string    `json:"phone"`
	Amount      int64     `json:"amount"`
	Invoices    int64     `json:"invoices"`
	Oldest      string    `json:"oldest" doc:"The earliest due date"`
}
type Entry struct {
	PaymentID   uuid.UUID `json:"paymentId"`
	InvoiceID   uuid.UUID `json:"invoiceId"`
	Date        string    `json:"date"`
	Kind        string    `json:"kind" enum:"payment,refund"`
	Number      string    `json:"number" doc:"The receipt's number"`
	Invoice     string    `json:"invoice"`
	Title       string    `json:"title"`
	Student     string    `json:"student"`
	AdmissionNo string    `json:"admissionNo"`
	Section     string    `json:"section"`
	Method      string    `json:"method"`
	Detail      string    `json:"detail" doc:"The payment's reference, or the refund's reason"`
	Amount      int64     `json:"amount" doc:"Below zero for refunds"`
}
type CheckoutPage struct {
	URL string `json:"url"`
}

type reason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"200" pattern:"\\S" patternDescription:"a reason"`
}

// notADate returns what is wrong with a date, or nothing.
func notADate(v string) string {
	if t, err := time.Parse(time.DateOnly, v); err != nil || t.Year() < 2000 || t.Year() > 2100 {
		return "must be a date"
	}
	return ""
}

// received checks the day money changed hands. A year back is allowed for late entry, and catches a mistyped year.
func received(v, notBefore string) string {
	if bad := notADate(v); bad != "" {
		return bad
	}
	yearAgo, _ := time.Parse(time.DateOnly, people.Today())
	switch {
	case v > people.Today():
		return "can't be in the future"
	case v < yearAgo.AddDate(-1, 0, 0).Format(time.DateOnly):
		return "is more than a year ago"
	case v < notBefore:
		return "is before the payment"
	}
	return ""
}

func one(field, problem string) error {
	if problem == "" {
		return nil
	}
	return httpapi.Invalid(map[string]string{field: problem})
}

func Routes(r httpapi.Router, cfg config.Config) {
	g := gateway(cfg)
	feeRoutes(r)
	invoiceRoutes(r, g != nil)
	paymentRoutes(r)
	waiverRoutes(r)
	reportRoutes(r)
	gatewayRoutes(r, g)
}

func feeRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/academic-years/{id}/fees", Permission: "fees:report", Summary: "List a year's fees and what has come in"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.List[FeeRow], error) {
			rows, err := sqlc.New(req.Tx).ListFees(ctx, in.ID)
			out := []FeeRow{}
			for _, f := range rows {
				out = append(out, FeeRow(f))
			}
			return &httpapi.List[FeeRow]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/fees/{id}", Permission: "fees:report", Summary: "A fee and its amounts for each class"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Fee], error) {
			q := sqlc.New(req.Tx)
			f, err := q.GetFee(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := Fee{ID: f.ID, Name: f.Name, YearID: f.YearID, Year: f.Year, DueOn: f.DueOn, IssuedAt: f.IssuedAt, Waiting: f.Waiting, Classes: []ClassAmounts{}}
			amounts, err := q.ListFeeAmounts(ctx, in.ID)
			for _, a := range amounts {
				if n := len(out.Classes); n == 0 || out.Classes[n-1].ClassID != a.ClassID {
					out.Classes = append(out.Classes, ClassAmounts{ClassID: a.ClassID})
				}
				c := &out.Classes[len(out.Classes)-1]
				c.Lines = append(c.Lines, Line{a.Name, a.Amount})
			}
			return &httpapi.One[Fee]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/fees", Permission: "fees:manage", Summary: "Add a fee, with another fee's amounts if wanted", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				YearID   uuid.UUID  `json:"yearId"`
				Name     string     `json:"name" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a name"`
				DueOn    string     `json:"dueOn"`
				CopyFrom *uuid.UUID `json:"copyFrom,omitempty"`
			}
		}) (*httpapi.One[people.Created], error) {
			if err := one("dueOn", notADate(in.Body.DueOn)); err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			id, err := q.CreateFee(ctx, sqlc.CreateFeeParams{SchoolID: req.School, YearID: in.Body.YearID, Name: strings.TrimSpace(in.Body.Name), DueOn: in.Body.DueOn})
			if err == nil && in.Body.CopyFrom != nil {
				err = q.CopyFeeAmounts(ctx, sqlc.CopyFeeAmountsParams{ToFee: id, FromFee: *in.Body.CopyFrom})
			}
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/fees/{id}", Permission: "fees:manage", Summary: "Rename a fee or move its due date, on its invoices too", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Name  string `json:"name" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a name"`
				DueOn string `json:"dueOn"`
			}
		}) (*httpapi.None, error) {
			if err := one("dueOn", notADate(in.Body.DueOn)); err != nil {
				return nil, err
			}
			q, name := sqlc.New(req.Tx), strings.TrimSpace(in.Body.Name)
			if _, err := httpapi.Changed(q.UpdateFee(ctx, sqlc.UpdateFeeParams{ID: in.ID, Name: name, DueOn: in.Body.DueOn})); err != nil {
				return nil, err
			}
			return nil, q.UpdateFeeInvoices(ctx, sqlc.UpdateFeeInvoicesParams{StructureID: &in.ID, Title: name, DueOn: in.Body.DueOn})
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/fees/{id}", Permission: "fees:manage", Summary: "Remove a fee that never had invoices", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).DeleteFee(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/fees/{id}/amounts", Permission: "fees:manage", Summary: "Set what one or more classes pay, replacing what they had", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				ClassIDs []uuid.UUID `json:"classIds" minItems:"1" maxItems:"30" uniqueItems:"true" nullable:"false"`
				Lines    []Line      `json:"lines" maxItems:"8" nullable:"false"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			f, err := q.LockFee(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if f.IssuedAt != nil {
				return nil, huma.Error409Conflict("Invoices have been sent for this fee. Withdraw them to change the amounts.")
			}
			for _, class := range in.Body.ClassIDs {
				if err := q.DropFeeAmounts(ctx, sqlc.DropFeeAmountsParams{StructureID: in.ID, ClassID: class}); err != nil {
					return nil, err
				}
				for i, l := range in.Body.Lines {
					if err := q.SaveFeeAmount(ctx, sqlc.SaveFeeAmountParams{SchoolID: req.School, StructureID: in.ID, ClassID: class, Position: int32(i), Name: strings.TrimSpace(l.Name), Amount: l.Amount}); err != nil {
						return nil, err
					}
				}
			}
			return nil, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/fees/{id}/issue", Permission: "fees:manage", Summary: "Send an invoice to every student who doesn't have one, and tell their families", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := q.LockFee(ctx, in.ID); err != nil {
				return nil, err
			}
			if n, err := Issue(ctx, q, req.School, in.ID, people.Today()); err != nil {
				return nil, err
			} else if n == 0 {
				return nil, huma.Error409Conflict("No student is waiting for an invoice. Check that the classes have students and amounts.")
			}
			return nil, q.NotifyInvoices(ctx, sqlc.NotifyInvoicesParams{FeeID: &in.ID})
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/fees/{id}/withdraw", Permission: "fees:manage", Summary: "Void all of a fee's invoices, if nobody has paid", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body reason
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			f, err := q.LockFee(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if f.IssuedAt == nil {
				return nil, huma.Error409Conflict("No invoices have been sent for this fee.")
			}
			if err := q.LockFeeInvoices(ctx, &in.ID); err != nil {
				return nil, err
			}
			if n, err := q.CountFeePaid(ctx, &in.ID); err != nil {
				return nil, err
			} else if n > 0 {
				return nil, huma.Error409Conflict(fmt.Sprintf("Money has been received on %d of these invoices. Void the wrong ones one at a time instead.", n))
			}
			if err := q.WithdrawFeeNotices(ctx, &in.ID); err != nil {
				return nil, err
			}
			if err := q.VoidFeeInvoices(ctx, sqlc.VoidFeeInvoicesParams{StructureID: &in.ID, VoidReason: strings.TrimSpace(in.Body.Reason)}); err != nil {
				return nil, err
			}
			return nil, q.SetFeeIssued(ctx, sqlc.SetFeeIssuedParams{ID: in.ID, Issued: false})
		})
}

// Issue makes the invoices still missing for a locked fee, and returns how many.
func Issue(ctx context.Context, q *sqlc.Queries, schoolID, fee uuid.UUID, on string) (int64, error) {
	n, err := q.CountFeeWaiting(ctx, fee)
	if err != nil || n == 0 {
		return n, err
	}
	last, err := q.TakeNumbers(ctx, sqlc.TakeNumbersParams{SchoolID: schoolID, Name: "invoice", N: n})
	if err != nil {
		return n, err
	}
	if _, err := q.IssueInvoices(ctx, sqlc.IssueInvoicesParams{ID: fee, First: last - n + 1, IssuedOn: on, N: n}); err != nil {
		return n, err
	}
	return n, q.SetFeeIssued(ctx, sqlc.SetFeeIssuedParams{ID: fee, Issued: true})
}

// lockInvoice holds an invoice and only then reads it, so its balance can't change until this request ends.
func lockInvoice(ctx context.Context, q *sqlc.Queries, id uuid.UUID, scope int32) (i sqlc.GetInvoiceRow, err error) {
	if err = q.LockInvoice(ctx, id); err != nil {
		return i, err
	}
	return q.GetInvoice(ctx, sqlc.GetInvoiceParams{ID: id, Scope: scope})
}

const school = 3 // everyone in the school, for steps the permission has already allowed

func number(prefix string, n int64) string { return fmt.Sprintf("%s-%05d", prefix, n) }

func invoiceRoutes(r httpapi.Router, online bool) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/invoices", Permission: "fees:report", Summary: "Find invoices"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			FeeID  string `query:"feeId" format:"uuid"`
			Search string `query:"search" maxLength:"100" doc:"A student's name, or an exact admission number, invoice number or class"`
			State  string `query:"state" enum:"unpaid,paid,overpaid,void"`
			Page   int32  `query:"page" default:"1" minimum:"1" maximum:"10000"`
		}) (*httpapi.One[InvoicePage], error) {
			p := sqlc.ListInvoicesParams{Search: strings.TrimSpace(in.Search), State: in.State, Skip: (in.Page - 1) * 50}
			if in.FeeID != "" {
				id, err := uuid.Parse(in.FeeID)
				if err != nil {
					return nil, pgx.ErrNoRows
				}
				p.FeeID = &id
			}
			rows, err := sqlc.New(req.Tx).ListInvoices(ctx, p)
			out := InvoicePage{Invoices: []InvoiceRow{}}
			for _, i := range rows {
				out.Total = i.Total
				out.Invoices = append(out.Invoices, InvoiceRow{i.ID, i.Number, i.Title, i.Student, i.AdmissionNo, i.Section, i.DueOn, i.VoidedAt, i.Billed, i.Waived, i.Paid, i.Refunded, i.Balance})
			}
			return &httpapi.One[InvoicePage]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/students/{id}/invoices", Permission: "fees:read", Summary: "A student's invoices"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[StudentFees], error) {
			q := sqlc.New(req.Tx)
			s, err := q.GetStudent(ctx, sqlc.GetStudentParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			rows, err := q.ListStudentInvoices(ctx, sqlc.ListStudentInvoicesParams{StudentID: in.ID, Scope: int32(req.Scope)})
			out := StudentFees{ID: s.ID, Name: s.Name, Invoices: []StudentInvoice{}}
			for _, i := range rows {
				out.Invoices = append(out.Invoices, StudentInvoice(i))
			}
			return &httpapi.One[StudentFees]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/students/{id}/invoices", Permission: "fees:manage", Summary: "Charge one student, such as for a lost book", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Title string `json:"title" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a title"`
				DueOn string `json:"dueOn"`
				Lines []Line `json:"lines" minItems:"1" maxItems:"8" nullable:"false"`
			}
		}) (*httpapi.One[people.Created], error) {
			if err := one("dueOn", notADate(in.Body.DueOn)); err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			if _, err := q.GetStudent(ctx, sqlc.GetStudentParams{ID: in.ID, Scope: school}); err != nil {
				return nil, err
			}
			section, err := q.CurrentSection(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			n, err := q.TakeNumbers(ctx, sqlc.TakeNumbersParams{SchoolID: req.School, Name: "invoice", N: 1})
			if err != nil {
				return nil, err
			}
			id, err := q.CreateInvoice(ctx, sqlc.CreateInvoiceParams{SchoolID: req.School, Number: number("INV", n), StudentID: in.ID, Title: strings.TrimSpace(in.Body.Title),
				Section: section, IssuedOn: people.Today(), DueOn: in.Body.DueOn})
			if err != nil {
				return nil, err
			}
			for i, l := range in.Body.Lines {
				if err := q.CreateInvoiceLine(ctx, sqlc.CreateInvoiceLineParams{SchoolID: req.School, InvoiceID: id, Position: int32(i), Name: strings.TrimSpace(l.Name), Amount: l.Amount}); err != nil {
					return nil, err
				}
			}
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, q.NotifyInvoices(ctx, sqlc.NotifyInvoicesParams{InvoiceID: &id})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/invoices/{id}", Permission: "fees:read", Summary: "An invoice and everything that has happened to it"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Invoice], error) {
			q := sqlc.New(req.Tx)
			i, err := q.GetInvoice(ctx, sqlc.GetInvoiceParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			out := Invoice{ID: i.ID, Number: i.Number, StudentID: i.StudentID, Student: i.Student, AdmissionNo: i.AdmissionNo, FeeID: i.StructureID, Title: i.Title, Section: i.Section,
				IssuedOn: i.IssuedOn, DueOn: i.DueOn, VoidedAt: i.VoidedAt, VoidReason: i.VoidReason, Billed: i.Billed, Waived: i.Waived, Paid: i.Paid, Refunded: i.Refunded, Balance: i.Balance,
				Payments: []PaymentRow{}, Refunds: []RefundRow{}, Waivers: []WaiverRow{}, Online: online}
			if out.Lines, err = lines(ctx, q, i.ID); err != nil {
				return nil, err
			}
			payments, err := q.ListPayments(ctx, i.ID)
			if err != nil {
				return nil, err
			}
			for _, p := range payments {
				out.Payments = append(out.Payments, PaymentRow(p))
			}
			refunds, err := q.ListRefunds(ctx, i.ID)
			if err != nil {
				return nil, err
			}
			for _, f := range refunds {
				out.Refunds = append(out.Refunds, RefundRow(f))
			}
			waivers, err := q.ListWaivers(ctx, i.ID)
			for _, w := range waivers {
				// Families see concessions once given. Staff notes about ones asked for or turned down stay with staff.
				if req.Scope >= school || w.Status == "approved" {
					out.Waivers = append(out.Waivers, WaiverRow(w))
				}
			}
			return &httpapi.One[Invoice]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/invoices/{id}/void", Permission: "fees:manage", Summary: "Cancel an invoice made by mistake. Money received must be refunded first", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body reason
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			i, err := lockInvoice(ctx, q, in.ID, school)
			if err != nil {
				return nil, err
			}
			if i.VoidedAt != nil {
				return nil, huma.Error409Conflict("This invoice is already void.")
			}
			if i.Paid != i.Refunded {
				return nil, huma.Error409Conflict("Refund the " + Rupees(i.Paid-i.Refunded) + " received on this invoice first.")
			}
			if err := q.WithdrawNotifications(ctx, "invoice:"+i.ID.String()); err != nil {
				return nil, err
			}
			return nil, q.VoidInvoice(ctx, sqlc.VoidInvoiceParams{ID: i.ID, VoidReason: strings.TrimSpace(in.Body.Reason)})
		})
}

func lines(ctx context.Context, q *sqlc.Queries, invoice uuid.UUID) ([]Line, error) {
	rows, err := q.ListInvoiceLines(ctx, invoice)
	out := []Line{}
	for _, l := range rows {
		out = append(out, Line(l))
	}
	return out, err
}

// Payment is money that has arrived for an invoice.
type Payment struct {
	InvoiceID  uuid.UUID
	RequestID  uuid.UUID
	Amount     int64
	Method     string
	Reference  string
	ReceivedOn string
}

// Pay saves a payment with its receipt, in the caller's transaction. A request that was already
// saved returns the first payment. Only an online payment may be more than the balance.
func Pay(ctx context.Context, tx pgx.Tx, schoolID uuid.UUID, p Payment) (uuid.UUID, error) {
	q := sqlc.New(tx)
	i, err := lockInvoice(ctx, q, p.InvoiceID, school)
	if err != nil {
		return uuid.Nil, err
	}
	if id, err := q.FindPayment(ctx, p.RequestID); !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	if p.Method != "online" {
		if i.Balance <= 0 {
			return uuid.Nil, huma.Error409Conflict("There is nothing left to pay on this invoice.")
		}
		if p.Amount > i.Balance {
			return uuid.Nil, one("amount", "is more than the "+Rupees(i.Balance)+" left to pay")
		}
	}
	s, err := q.GetSchool(ctx, schoolID)
	if err != nil {
		return uuid.Nil, err
	}
	r := Receipt{School: s.Name, Address: strings.Join(slices.DeleteFunc([]string{s.Address, s.City, s.State, s.Pin}, func(s string) bool { return s == "" }), ", "), Date: p.ReceivedOn, Student: i.Student, AdmissionNo: i.AdmissionNo, Section: i.Section, Invoice: i.Number, Title: i.Title,
		Waived: i.Waived, PaidBefore: i.Paid - i.Refunded, Amount: p.Amount, Method: p.Method, Reference: p.Reference, Balance: i.Balance - p.Amount}
	if r.Lines, err = lines(ctx, q, i.ID); err != nil {
		return uuid.Nil, err
	}
	if r.ReceivedBy, err = q.UserName(ctx); err != nil {
		return uuid.Nil, err
	}
	n, err := q.TakeNumbers(ctx, sqlc.TakeNumbersParams{SchoolID: schoolID, Name: "receipt", N: 1})
	if err != nil {
		return uuid.Nil, err
	}
	r.Number = number("RCP", n)
	receipt, err := json.Marshal(r)
	if err != nil {
		return uuid.Nil, err
	}
	id, err := q.CreatePayment(ctx, sqlc.CreatePaymentParams{SchoolID: schoolID, InvoiceID: i.ID, RequestID: p.RequestID, Number: r.Number, Amount: p.Amount, Method: p.Method,
		Reference: p.Reference, ReceivedOn: p.ReceivedOn, Receipt: receipt})
	if err != nil {
		return uuid.Nil, err
	}
	return id, q.NotifyPayment(ctx, id)
}

func paymentRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/invoices/{id}/payments", Permission: "fees:manage", Summary: "Record money received, and make its receipt", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				RequestID  uuid.UUID `json:"requestId" doc:"Made by the form, so sending it twice saves it once"`
				Amount     int64     `json:"amount" minimum:"1"`
				Method     string    `json:"method" enum:"cash,upi,card,cheque,bank_transfer"`
				Reference  string    `json:"reference,omitempty" maxLength:"60" doc:"Needed unless paid in cash"`
				ReceivedOn string    `json:"receivedOn"`
			}
		}) (*httpapi.One[people.Created], error) {
			b := in.Body
			b.Reference = strings.TrimSpace(b.Reference)
			bad := map[string]string{}
			if b.Method != "cash" && b.Reference == "" {
				bad["reference"] = "is needed to find this payment in the bank statement"
			}
			if p := received(b.ReceivedOn, ""); p != "" {
				bad["receivedOn"] = p
			}
			if err := httpapi.Invalid(bad); err != nil {
				return nil, err
			}
			id, err := Pay(ctx, req.Tx, req.School, Payment{InvoiceID: in.ID, RequestID: b.RequestID, Amount: b.Amount, Method: b.Method, Reference: b.Reference, ReceivedOn: b.ReceivedOn})
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payments/{id}/refunds", Permission: "fees:manage", Summary: "Record money given back, or a payment that never arrived", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				RequestID  uuid.UUID `json:"requestId"`
				Amount     int64     `json:"amount" minimum:"1"`
				Method     string    `json:"method" enum:"cash,upi,card,cheque,bank_transfer,online"`
				RefundedOn string    `json:"refundedOn"`
				Reason     string    `json:"reason" minLength:"1" maxLength:"200" pattern:"\\S" patternDescription:"a reason"`
			}
		}) (*httpapi.None, error) {
			q, find := sqlc.New(req.Tx), sqlc.GetPaymentParams{ID: in.ID, Scope: school}
			p, err := q.GetPayment(ctx, find)
			if err != nil {
				return nil, err
			}
			if err := q.LockInvoice(ctx, p.InvoiceID); err != nil {
				return nil, err
			}
			if done, err := q.RefundSaved(ctx, in.Body.RequestID); err != nil || done {
				return nil, err
			}
			if p, err = q.GetPayment(ctx, find); err != nil { // again, now that nobody else can refund it
				return nil, err
			}
			bad := map[string]string{}
			if left := p.Amount - p.Refunded; in.Body.Amount > left {
				bad["amount"] = "is more than the " + Rupees(left) + " left of this payment"
			}
			if problem := received(in.Body.RefundedOn, p.ReceivedOn); problem != "" {
				bad["refundedOn"] = problem
			}
			if err := httpapi.Invalid(bad); err != nil {
				return nil, err
			}
			return nil, q.CreateRefund(ctx, sqlc.CreateRefundParams{SchoolID: req.School, PaymentID: p.ID, RequestID: in.Body.RequestID, Amount: in.Body.Amount, Method: in.Body.Method,
				Reason: strings.TrimSpace(in.Body.Reason), RefundedOn: in.Body.RefundedOn})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payments/{id}/receipt.pdf", Permission: "fees:read", Summary: "A payment's receipt"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*pdf.File, error) {
			q := sqlc.New(req.Tx)
			p, err := q.GetPayment(ctx, sqlc.GetPaymentParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			look, err := q.ReportLook(ctx, req.School)
			if err != nil {
				return nil, err
			}
			var r Receipt
			if err := json.Unmarshal(p.Receipt, &r); err != nil {
				return nil, err
			}
			doc, err := drawReceipt(r, p.Refunded, look.Colours, look.Logo)
			if err != nil {
				return nil, err
			}
			return doc.File(p.Number)
		})
}

func waiverRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/waivers", Permission: "fees:report", Summary: "Concessions waiting for a decision"},
		func(ctx context.Context, req *httpapi.Request, _ *struct{}) (*httpapi.List[PendingWaiver], error) {
			rows, err := sqlc.New(req.Tx).ListPendingWaivers(ctx)
			out := []PendingWaiver{}
			for _, w := range rows {
				w.Yours = w.Yours && req.Person.Scope("fees:approve") >= school
				out = append(out, PendingWaiver(w))
			}
			return &httpapi.List[PendingWaiver]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/invoices/{id}/waivers", Permission: "fees:manage", Summary: "Ask for a concession. It counts once someone else approves it", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Amount int64  `json:"amount" minimum:"1"`
				Reason string `json:"reason" minLength:"1" maxLength:"200" pattern:"\\S" patternDescription:"a reason"`
			}
		}) (*httpapi.One[people.Created], error) {
			q := sqlc.New(req.Tx)
			i, err := lockInvoice(ctx, q, in.ID, school)
			if err != nil {
				return nil, err
			}
			if in.Body.Amount > i.Balance {
				return nil, one("amount", "is more than the "+Rupees(max(0, i.Balance))+" left to pay")
			}
			id, err := q.CreateWaiver(ctx, sqlc.CreateWaiverParams{SchoolID: req.School, InvoiceID: i.ID, Amount: in.Body.Amount, Reason: strings.TrimSpace(in.Body.Reason)})
			if err != nil {
				return nil, err
			}
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, q.NotifyWaiver(ctx, id)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/waivers/{id}/decision", Permission: "fees:approve", Summary: "Approve or turn down a concession someone else asked for", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Approve bool `json:"approve"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			w, err := q.GetWaiver(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if !w.Yours {
				return nil, huma.Error403Forbidden("Someone else must decide this: you asked for it, or it is for your own child.")
			}
			i, err := lockInvoice(ctx, q, w.InvoiceID, school)
			if err != nil {
				return nil, err
			}
			if w, err = q.GetWaiver(ctx, in.ID); err != nil { // again, now that nobody else can decide it
				return nil, err
			}
			if w.Status != "pending" || i.VoidedAt != nil {
				return nil, huma.Error409Conflict("This has already been decided, or its invoice is void.")
			}
			status := "rejected"
			if in.Body.Approve {
				if status = "approved"; w.Amount > i.Balance {
					return nil, huma.Error409Conflict("Only " + Rupees(max(0, i.Balance)) + " is left to pay now, less than this concession. Turn it down and ask for a new one.")
				}
			}
			if err := q.WithdrawNotifications(ctx, "waiver:"+w.ID.String()); err != nil {
				return nil, err
			}
			return nil, q.DecideWaiver(ctx, sqlc.DecideWaiverParams{ID: w.ID, Status: status})
		})
}

type Period struct {
	From string `query:"from" required:"true" doc:"First day, such as 2026-02-01"`
	To   string `query:"to" required:"true" doc:"Last day"`
}

// entries lists a period of up to a year.
func (p *Period) entries(ctx context.Context, tx pgx.Tx) ([]Entry, error) {
	if notADate(p.From) != "" || notADate(p.To) != "" || p.To < p.From {
		return nil, huma.Error422UnprocessableEntity("Choose a first and a last day.")
	}
	if from, _ := time.Parse(time.DateOnly, p.From); p.To >= from.AddDate(1, 0, 1).Format(time.DateOnly) {
		return nil, huma.Error422UnprocessableEntity("Choose a year or less.")
	}
	rows, err := sqlc.New(tx).ListCollections(ctx, sqlc.ListCollectionsParams{FromDate: p.From, ToDate: p.To})
	out := []Entry{}
	for _, e := range rows {
		out = append(out, Entry(e))
	}
	return out, err
}

// Statement is a file for a spreadsheet.
type Statement struct {
	ContentType  string `header:"Content-Type"`
	Disposition  string `header:"Content-Disposition"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

// cell stops a spreadsheet from running a name or reference as a formula.
func cell(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func writeStatement(entries []Entry) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("\ufeff") // or Excel misreads names in Indian scripts
	w := csv.NewWriter(&out)
	rows := [][]string{{"Date", "Type", "Receipt", "Invoice", "For", "Student", "Admission no", "Class", "Method", "Reference or reason", "Amount in rupees"}}
	for _, e := range entries {
		sign, paise := "", e.Amount
		if paise < 0 {
			sign, paise = "-", -paise
		}
		rows = append(rows, []string{e.Date, e.Kind, e.Number, e.Invoice, cell(e.Title), cell(e.Student), cell(e.AdmissionNo), cell(e.Section), methods[e.Method], cell(e.Detail),
			sign + strconv.FormatInt(paise/100, 10) + fmt.Sprintf(".%02d", paise%100)})
	}
	err := w.WriteAll(rows)
	return out.Bytes(), err
}

func reportRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/fee-dues", Permission: "fees:report", Summary: "Students with fees past their due date, most owed first"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			ClassID string `query:"classId" format:"uuid"`
		}) (*httpapi.List[Overdue], error) {
			p := sqlc.ListUnpaidParams{Today: people.Today()}
			if in.ClassID != "" {
				id, err := uuid.Parse(in.ClassID)
				if err != nil {
					return nil, pgx.ErrNoRows
				}
				p.ClassID = &id
			}
			rows, err := sqlc.New(req.Tx).ListUnpaid(ctx, p)
			out := []Overdue{}
			for _, o := range rows {
				out = append(out, Overdue(o))
			}
			return &httpapi.List[Overdue]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/fee-collections", Permission: "fees:report", Summary: "Every payment and refund in a period, to check against the bank"},
		func(ctx context.Context, req *httpapi.Request, in *Period) (*httpapi.List[Entry], error) {
			out, err := in.entries(ctx, req.Tx)
			return &httpapi.List[Entry]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/fee-collections.csv", Permission: "fees:report", Summary: "The same, as a file for a spreadsheet"},
		func(ctx context.Context, req *httpapi.Request, in *Period) (*Statement, error) {
			entries, err := in.entries(ctx, req.Tx)
			if err != nil {
				return nil, err
			}
			body, err := writeStatement(entries)
			return &Statement{"text/csv; charset=utf-8", `attachment; filename="collections-` + in.From + "-to-" + in.To + `.csv"`, "private, no-store", body}, err
		})
}
