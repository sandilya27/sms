// Package reports adds up attendance, fees and exam results for a school's leaders.
package reports

import (
	"cmp"
	"context"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/exams"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

func Routes(r httpapi.Router) {
	attendanceRoutes(r)
	feeRoutes(r)
	examRoutes(r)
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

// percent has one decimal, the way it is shown.
func percent(part, whole float64) float64 {
	if whole == 0 {
		return 0
	}
	return round1(part / whole * 100)
}

func number(f float64) string { return strconv.FormatFloat(math.Round(f*100)/100, 'f', -1, 64) }

// ---------------------------------------------------------------- Attendance

type Period struct {
	From string `query:"from" required:"true" format:"date" doc:"First day, such as 2026-02-01"`
	To   string `query:"to" required:"true" format:"date" doc:"Last day, at most a year later"`
}

func (p *Period) students(ctx context.Context, req *httpapi.Request) ([]sqlc.AttendanceByStudentRow, error) {
	from, bad := time.Parse(time.DateOnly, p.From)
	to, worse := time.Parse(time.DateOnly, p.To)
	if bad != nil || worse != nil || to.Before(from) {
		return nil, huma.Error422UnprocessableEntity("Choose a first and a last day.")
	}
	if to.After(from.AddDate(1, 0, 0)) {
		return nil, huma.Error422UnprocessableEntity("Choose a year or less.")
	}
	return sqlc.New(req.Tx).AttendanceByStudent(ctx, sqlc.AttendanceByStudentParams{FromDate: p.From, ToDate: p.To})
}

type SectionAttendance struct {
	ID       uuid.UUID `json:"id"`
	Section  string    `json:"section"`
	Students int       `json:"students"`
	Percent  float64   `json:"percent"`
	Low      int       `json:"low" doc:"Students below the line"`
}
type LowAttendance struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Section  string    `json:"section"`
	Days     int64     `json:"days"`
	Attended float64   `json:"attended"`
	Excused  int64     `json:"excused" doc:"Days missed on approved leave"`
	Percent  float64   `json:"percent"`
}
type AttendanceReport struct {
	Percent  float64             `json:"percent"`
	Students int                 `json:"students"`
	Sections []SectionAttendance `json:"sections" nullable:"false"`
	Low      []LowAttendance     `json:"low" nullable:"false" doc:"Students at the school now who are below the line, lowest first"`
}

func attendanceReport(rows []sqlc.AttendanceByStudentRow, below float64) AttendanceReport {
	out := AttendanceReport{Sections: []SectionAttendance{}, Low: []LowAttendance{}}
	var days, attended, allDays, allAttended float64
	people := map[uuid.UUID]bool{}
	for i, s := range rows {
		if i == 0 || rows[i-1].SectionID != s.SectionID {
			out.Sections = append(out.Sections, SectionAttendance{ID: s.SectionID, Section: s.Section})
			days, attended = 0, 0
		}
		x := &out.Sections[len(out.Sections)-1]
		people[s.ID] = true
		days += float64(s.Days)
		attended += s.Attended
		allDays += float64(s.Days)
		allAttended += s.Attended
		x.Students++
		x.Percent = percent(attended, days)
		// Compared before rounding, so 74.96 is still below 75.
		if !s.HasLeft && s.Attended/float64(s.Days)*100 < below-1e-9 {
			x.Low++
			out.Low = append(out.Low, LowAttendance{s.ID, s.Name, s.Section, s.Days, math.Round(s.Attended*100) / 100, s.Excused, percent(s.Attended, float64(s.Days))})
		}
	}
	out.Students, out.Percent = len(people), percent(allAttended, allDays)
	slices.SortStableFunc(out.Low, func(a, b LowAttendance) int { return cmp.Compare(a.Percent, b.Percent) })
	return out
}

func attendanceRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/reports/attendance", Permission: "attendance:report", Summary: "Attendance in a period, by section, and who is below a line"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Period
			Below float64 `query:"below" default:"75" minimum:"1" maximum:"100"`
		}) (*httpapi.One[AttendanceReport], error) {
			rows, err := in.students(ctx, req)
			return &httpapi.One[AttendanceReport]{Body: attendanceReport(rows, in.Below)}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/reports/attendance.csv", Permission: "attendance:report", Summary: "Every student's attendance in the period, for a spreadsheet"},
		func(ctx context.Context, req *httpapi.Request, in *Period) (*httpapi.Sheet, error) {
			rows, err := in.students(ctx, req)
			if err != nil {
				return nil, err
			}
			sheet := [][]string{{"Class", "Admission no", "Student", "Days", "Attended", "Absent", "Late", "Absent on leave", "Percent"}}
			for _, s := range rows {
				days := float64(s.Days)
				sheet = append(sheet, []string{httpapi.Cell(s.Section), httpapi.Cell(s.AdmissionNo), httpapi.Cell(s.Name), number(days), number(s.Attended), number(days - s.Attended),
					strconv.FormatInt(s.Late, 10), strconv.FormatInt(s.Excused, 10), number(percent(s.Attended, days))})
			}
			httpapi.Audit(ctx, r.Pool, req, "export.downloaded", map[string]string{"file": "Attendance report", "from": in.From, "to": in.To})
			return httpapi.NewSheet("attendance-"+in.From+"-to-"+in.To, sheet)
		})
}

// ---------------------------------------------------------------- Fees

type Year struct {
	YearID uuid.UUID `query:"yearId" required:"true"`
}
type SectionFees struct {
	Section  string `json:"section" doc:"Empty for students with no class that year"`
	Students int    `json:"students"`
	Owing    int    `json:"owing" doc:"Students with something overdue"`
	Billed   int64  `json:"billed"`
	Waived   int64  `json:"waived"`
	Paid     int64  `json:"paid" doc:"Less refunds"`
	Balance  int64  `json:"balance"`
	Overdue  int64  `json:"overdue"`
}
type MonthMoney struct {
	Month    string `json:"month"`
	Received int64  `json:"received"`
	Refunded int64  `json:"refunded"`
}
type FeeReport struct {
	Total    SectionFees   `json:"total"`
	Sections []SectionFees `json:"sections" nullable:"false"`
	Months   []MonthMoney  `json:"months" nullable:"false" doc:"All money by the day it moved, whichever year it was billed for"`
}

func (f *SectionFees) add(s sqlc.FeesByStudentRow) {
	f.Students++
	f.Billed += s.Billed
	f.Waived += s.Waived
	f.Paid += s.Paid
	f.Balance += s.Balance
	f.Overdue += s.Overdue
	if s.Overdue > 0 {
		f.Owing++
	}
}

func feeRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/reports/fees", Permission: "fees:report", Summary: "A year's fees by section, and the money that came in each month"},
		func(ctx context.Context, req *httpapi.Request, in *Year) (*httpapi.One[FeeReport], error) {
			q, today := sqlc.New(req.Tx), people.Today()
			rows, err := q.FeesByStudent(ctx, sqlc.FeesByStudentParams{Today: today, YearID: in.YearID})
			if err != nil {
				return nil, err
			}
			out := FeeReport{Sections: []SectionFees{}, Months: []MonthMoney{}}
			for i, s := range rows {
				if i == 0 || rows[i-1].Section != s.Section {
					out.Sections = append(out.Sections, SectionFees{Section: s.Section})
				}
				out.Sections[len(out.Sections)-1].add(s)
				out.Total.add(s)
			}
			months, err := q.MoneyByMonth(ctx, sqlc.MoneyByMonthParams{Today: today, YearID: in.YearID})
			for _, m := range months {
				out.Months = append(out.Months, MonthMoney(m))
			}
			return &httpapi.One[FeeReport]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/reports/fees.csv", Permission: "fees:report", Summary: "Every student's fees for the year, for a spreadsheet"},
		func(ctx context.Context, req *httpapi.Request, in *Year) (*httpapi.Sheet, error) {
			rows, err := sqlc.New(req.Tx).FeesByStudent(ctx, sqlc.FeesByStudentParams{Today: people.Today(), YearID: in.YearID})
			if err != nil {
				return nil, err
			}
			cell, money := httpapi.Cell, httpapi.Rupees
			sheet := [][]string{{"Class", "Admission no", "Student", "Billed", "Concession", "Paid less refunds", "Balance", "Overdue"}}
			for _, s := range rows {
				sheet = append(sheet, []string{cell(s.Section), cell(s.AdmissionNo), cell(s.Name), money(s.Billed), money(s.Waived), money(s.Paid), money(s.Balance), money(s.Overdue)})
			}
			httpapi.Audit(ctx, r.Pool, req, "export.downloaded", map[string]string{"file": "Fee report"})
			return httpapi.NewSheet("fees-by-student", sheet)
		})
}

// ---------------------------------------------------------------- Exams

type PublishedExam struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Year string    `json:"year"`
}
type SectionResults struct {
	ID       uuid.UUID `json:"id"`
	Section  string    `json:"section"`
	Students int       `json:"students"`
	Passed   int       `json:"passed" doc:"Passed every subject"`
	Average  float64   `json:"average"`
}
type SubjectResults struct {
	SectionID uuid.UUID `json:"sectionId"`
	Section   string    `json:"section"`
	Subject   string    `json:"subject"`
	Sat       int       `json:"sat"`
	Absent    int       `json:"absent"`
	Passed    int       `json:"passed"`
	Average   float64   `json:"average" doc:"Percentage, of those who sat it"`
}
type GradeCount struct {
	Grade    string `json:"grade"`
	Students int    `json:"students"`
}
type ExamReport struct {
	PassPercent int32            `json:"passPercent"`
	Students    int              `json:"students"`
	Passed      int              `json:"passed"`
	Average     float64          `json:"average"`
	Sections    []SectionResults `json:"sections" nullable:"false"`
	Subjects    []SubjectResults `json:"subjects" nullable:"false" doc:"One for each section and subject"`
	Grades      []GradeCount     `json:"grades" nullable:"false" doc:"Best first, with none left out"`
}

func examReport(cards []sqlc.ExamCardsRow) (ExamReport, error) {
	out := ExamReport{Students: len(cards), Sections: []SectionResults{}, Subjects: []SubjectResults{}, Grades: []GradeCount{}}
	if len(cards) == 0 {
		return out, nil
	}
	var scale exams.Scale // published together, so every card has the same one
	if err := json.Unmarshal(cards[0].Scale, &scale); err != nil {
		return out, err
	}
	out.PassPercent = scale.PassPercent
	grades, all := map[string]int{}, 0.0
	type key struct {
		section uuid.UUID
		subject string
	}
	subjects := map[key]int{}
	sums, subjectSums := []float64{}, []float64{}
	for i, c := range cards {
		if i == 0 || cards[i-1].SectionID != c.SectionID {
			out.Sections = append(out.Sections, SectionResults{ID: c.SectionID, Section: c.Section})
			sums = append(sums, 0)
		}
		x := &out.Sections[len(out.Sections)-1]
		x.Students++
		sums[len(sums)-1] += c.Percent
		x.Average = round1(sums[len(sums)-1] / float64(x.Students))
		all += c.Percent
		grades[c.Grade]++
		if c.Passed {
			x.Passed++
			out.Passed++
		}
		var results []exams.SubjectResult
		if err := json.Unmarshal(c.Subjects, &results); err != nil {
			return out, err
		}
		for _, j := range results {
			k := key{c.SectionID, j.Subject}
			n, ok := subjects[k]
			if !ok {
				n = len(out.Subjects)
				subjects[k] = n
				out.Subjects = append(out.Subjects, SubjectResults{SectionID: c.SectionID, Section: c.Section, Subject: j.Subject})
				subjectSums = append(subjectSums, 0)
			}
			s := &out.Subjects[n]
			if j.Absent {
				s.Absent++
				continue
			}
			s.Sat++
			subjectSums[n] += j.Total / float64(j.MaxMarks+j.InternalMax) * 100
			s.Average = round1(subjectSums[n] / float64(s.Sat))
			if j.Passed {
				s.Passed++
			}
		}
	}
	out.Average = round1(all / float64(len(cards)))
	for _, b := range scale.Bands {
		out.Grades = append(out.Grades, GradeCount{b.Name, grades[b.Name]})
	}
	return out, nil
}

func examRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/reports/exams", Permission: "exams:report", Summary: "Published exams, latest first"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[PublishedExam], error) {
			rows, err := sqlc.New(req.Tx).PublishedExams(ctx)
			out := []PublishedExam{}
			for _, e := range rows {
				out = append(out, PublishedExam(e))
			}
			return &httpapi.List[PublishedExam]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/reports/exams/{id}", Permission: "exams:report", Summary: "How each section and subject did in a published exam"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[ExamReport], error) {
			cards, err := sqlc.New(req.Tx).ExamCards(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out, err := examReport(cards)
			return &httpapi.One[ExamReport]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/reports/exams/{id}/file.csv", Permission: "exams:report", Summary: "The same by section and subject, for a spreadsheet"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.Sheet, error) {
			cards, err := sqlc.New(req.Tx).ExamCards(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			report, err := examReport(cards)
			if err != nil {
				return nil, err
			}
			sheet := [][]string{{"Class", "Subject", "Sat", "Absent", "Passed", "Average percent"}}
			for _, s := range report.Subjects {
				sheet = append(sheet, []string{httpapi.Cell(s.Section), httpapi.Cell(s.Subject), strconv.Itoa(s.Sat), strconv.Itoa(s.Absent), strconv.Itoa(s.Passed), number(s.Average)})
			}
			httpapi.Audit(ctx, r.Pool, req, "export.downloaded", map[string]string{"file": "Exam report"})
			return httpapi.NewSheet("exam-by-subject", sheet)
		})
}
