// Package attendance holds student registers and staff attendance.
package attendance

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

type RegisterRow struct {
	SectionID uuid.UUID  `json:"sectionId"`
	Section   string     `json:"section"`
	PeriodID  *uuid.UUID `json:"periodId,omitempty"`
	Period    string     `json:"period"`
	StartsAt  string     `json:"startsAt"`
	Subject   string     `json:"subject"`
	Teacher   string     `json:"teacher"`
	TakenAt   *time.Time `json:"takenAt,omitempty"`
	TakenBy   string     `json:"takenBy"`
	Absent    int64      `json:"absent"`
	Yours     bool       `json:"yours" doc:"The caller is the one expected to take it"`
}
type RegisterDay struct {
	Mode      string        `json:"mode" enum:"day,period"`
	Registers []RegisterRow `json:"registers" nullable:"false"`
}
type DayTotal struct {
	Date     string `json:"date"`
	Marks    int64  `json:"marks"`
	Attended int64  `json:"attended" doc:"Present or late"`
}
type RegisterStudent struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	AdmissionNo string    `json:"admissionNo"`
	Status      string    `json:"status" doc:"Empty before the register is taken"`
	OnLeave     bool      `json:"onLeave"`
}
type Register struct {
	Section  string            `json:"section"`
	Period   string            `json:"period"`
	TakenAt  *time.Time        `json:"takenAt,omitempty"`
	TakenBy  string            `json:"takenBy"`
	Students []RegisterStudent `json:"students" nullable:"false"`
}
type Mark struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status" enum:"present,absent,late"`
}
type StaffMark struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status" enum:"present,absent,late,half_day"`
}
type StaffRow struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	EmployeeNo string    `json:"employeeNo"`
	JobTitle   string    `json:"jobTitle"`
	Status     string    `json:"status"`
	OnLeave    bool      `json:"onLeave"`
}

// Day is one person on one date. A school that marks every period has several lessons a day.
type Day struct {
	Date    string `json:"date"`
	Lessons int64  `json:"lessons"`
	Missed  int64  `json:"missed"`
	Late    int64  `json:"late"`
	HalfDay bool   `json:"halfDay"`
	Excused bool   `json:"excused" doc:"Approved leave covers the date"`
}
type Summary struct {
	Days     int     `json:"days"`
	Attended float64 `json:"attended" doc:"In days. Missing 2 of 8 periods counts as 0.75"`
	Marks    []Day   `json:"marks" nullable:"false" doc:"Newest first"`
}

func (s *Summary) add(d Day) {
	s.Days++
	s.Attended += float64(d.Lessons-d.Missed) / float64(d.Lessons)
	if d.HalfDay {
		s.Attended -= 0.5
	}
	s.Marks = append(s.Marks, d)
}

type MonthStudent struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	AdmissionNo string    `json:"admissionNo"`
	Summary
}

type Which struct {
	httpapi.ByID
	Date   string `query:"date" required:"true" format:"date"`
	Period string `query:"period" format:"uuid" doc:"Leave out for the whole day"`
}

// period is nil for the whole day.
func (w Which) period() (*uuid.UUID, error) {
	if w.Period == "" {
		return nil, nil
	}
	id, err := uuid.Parse(w.Period)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("The period is not valid.")
	}
	return &id, nil
}

var errListChanged = huma.Error409Conflict("The list of people has changed since you opened it. Reload the page and try again.")

// complete checks that the marks cover exactly the people on the list.
func complete(want map[uuid.UUID]bool, ids []uuid.UUID) error {
	for _, id := range ids {
		if !want[id] {
			return errListChanged
		}
		delete(want, id)
	}
	if len(want) > 0 {
		return errListChanged
	}
	return nil
}

func Routes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/registers", Permission: "attendance:manage", Summary: "Registers to take on a date"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Date string `query:"date" required:"true" format:"date"`
		}) (*httpapi.One[RegisterDay], error) {
			q := sqlc.New(req.Tx)
			mode, err := q.AttendanceMode(ctx, req.School)
			if err != nil {
				return nil, err
			}
			out := RegisterDay{mode, []RegisterRow{}}
			if mode == "period" {
				rows, err := q.ListPeriodRegisters(ctx, sqlc.ListPeriodRegistersParams{Date: in.Date, Scope: int32(req.Scope)})
				for _, x := range rows {
					out.Registers = append(out.Registers, RegisterRow{SectionID: x.SectionID, Section: x.Section, PeriodID: &x.PeriodID, Period: x.Period, StartsAt: x.StartsAt,
						Subject: x.Subject, Teacher: x.Teacher, TakenAt: x.TakenAt, TakenBy: x.TakenBy, Absent: x.Absent, Yours: true})
				}
				return &httpapi.One[RegisterDay]{Body: out}, err
			}
			rows, err := q.ListDayRegisters(ctx, sqlc.ListDayRegistersParams{Date: in.Date, Scope: int32(req.Scope)})
			for _, x := range rows {
				out.Registers = append(out.Registers, RegisterRow{SectionID: x.SectionID, Section: x.Section, TakenAt: x.TakenAt, TakenBy: x.TakenBy, Absent: x.Absent, Yours: x.Yours})
			}
			return &httpapi.One[RegisterDay]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/attendance/recent", Permission: "attendance:manage", Summary: "Attendance on each day of the three weeks up to a date"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Date string `query:"date" required:"true" format:"date"`
		}) (*httpapi.List[DayTotal], error) {
			rows, err := sqlc.New(req.Tx).ListRecentDays(ctx, sqlc.ListRecentDaysParams{Date: in.Date, Scope: int32(req.Scope)})
			out := []DayTotal{}
			for _, x := range rows {
				out = append(out, DayTotal(x))
			}
			return &httpapi.List[DayTotal]{Body: out}, err
		})

	students := func(ctx context.Context, q *sqlc.Queries, req *httpapi.Request, w Which) (sqlc.GetRegisterRow, []sqlc.ListRegisterStudentsRow, *uuid.UUID, error) {
		period, err := w.period()
		if err != nil {
			return sqlc.GetRegisterRow{}, nil, nil, err
		}
		g, err := q.GetRegister(ctx, sqlc.GetRegisterParams{SectionID: w.ID, Date: w.Date, PeriodID: period, Scope: int32(req.Scope)})
		if err != nil {
			return g, nil, nil, err
		}
		rows, err := q.ListRegisterStudents(ctx, sqlc.ListRegisterStudentsParams{SectionID: w.ID, Date: w.Date, PeriodID: period})
		return g, rows, period, err
	}
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/sections/{id}/register", Permission: "attendance:manage", Summary: "One register, ready to take or correct"},
		func(ctx context.Context, req *httpapi.Request, in *Which) (*httpapi.One[Register], error) {
			g, rows, _, err := students(ctx, sqlc.New(req.Tx), req, *in)
			out := Register{g.Section, g.Period, g.TakenAt, g.TakenBy, []RegisterStudent{}}
			for _, s := range rows {
				out.Students = append(out.Students, RegisterStudent(s))
			}
			return &httpapi.One[Register]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/sections/{id}/register", Permission: "attendance:manage", Summary: "Take or correct a register. Guardians are told about new absences", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Which
			Body struct {
				Marks []Mark `json:"marks" minItems:"1" maxItems:"600" nullable:"false"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			g, rows, period, err := students(ctx, q, req, in.Which)
			if err != nil {
				return nil, err
			}
			if in.Date > people.Today() {
				return nil, huma.Error422UnprocessableEntity("Attendance can't be taken for a future date.")
			}
			if g.TakenAt == nil { // an old register can still be corrected after the school's settings or timetable change
				mode, err := q.AttendanceMode(ctx, req.School)
				if err != nil {
					return nil, err
				}
				switch {
				case !g.InYear:
					return nil, huma.Error422UnprocessableEntity("That date is outside this section's academic year.")
				case (mode == "period") != (period != nil):
					return nil, huma.Error409Conflict("Your school has changed how it takes attendance. Open Attendance again.")
				case period != nil && !g.HasLesson:
					return nil, huma.Error422UnprocessableEntity("This section has no lesson in that period.")
				}
			}
			want := map[uuid.UUID]bool{}
			for _, s := range rows {
				want[s.ID] = true
			}
			ids, statuses := []uuid.UUID{}, []string{}
			for _, m := range in.Body.Marks {
				ids, statuses = append(ids, m.ID), append(statuses, m.Status)
			}
			if err := complete(want, ids); err != nil {
				return nil, err
			}
			id, err := q.SaveRegister(ctx, sqlc.SaveRegisterParams{SchoolID: req.School, SectionID: in.ID, Date: in.Date, PeriodID: period})
			if err != nil {
				return nil, err
			}
			if err := q.SaveMarks(ctx, sqlc.SaveMarksParams{RegisterID: id, Students: ids, Statuses: statuses}); err != nil {
				return nil, err
			}
			if err := q.WithdrawAbsent(ctx, id); err != nil {
				return nil, err
			}
			if today, _ := time.Parse(time.DateOnly, people.Today()); in.Date < today.AddDate(0, 0, -7).Format(time.DateOnly) {
				return nil, nil // filling in old records shouldn't worry anyone
			}
			return nil, q.NotifyAbsent(ctx, id)
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/sections/{id}/attendance", Permission: "attendance:manage", Summary: "A section's register for one month"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Month string `query:"month" required:"true" pattern:"^20[0-9]{2}-(0[1-9]|1[0-2])$" patternDescription:"a month, such as 2026-06"`
		}) (*httpapi.List[MonthStudent], error) {
			rows, err := sqlc.New(req.Tx).ListMonthMarks(ctx, sqlc.ListMonthMarksParams{SectionID: in.ID, Month: in.Month + "-01", Scope: int32(req.Scope)})
			out := []MonthStudent{}
			for _, m := range rows {
				if len(out) == 0 || out[len(out)-1].ID != m.ID {
					out = append(out, MonthStudent{ID: m.ID, Name: m.Name, AdmissionNo: m.AdmissionNo})
				}
				out[len(out)-1].add(Day{Date: m.Date, Lessons: m.Lessons, Missed: m.Missed, Late: m.Late, Excused: m.Excused})
			}
			return &httpapi.List[MonthStudent]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/students/{id}/attendance", Permission: "attendance:read", Summary: "A student's attendance this year"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Summary], error) {
			q := sqlc.New(req.Tx)
			// Says "not found" rather than showing an empty record for someone else's child.
			if _, err := q.GetStudent(ctx, sqlc.GetStudentParams{ID: in.ID, Scope: int32(req.Scope)}); err != nil {
				return nil, err
			}
			rows, err := q.ListStudentDays(ctx, sqlc.ListStudentDaysParams{StudentID: in.ID, Scope: int32(req.Scope)})
			out := Summary{Marks: []Day{}}
			for _, d := range rows {
				out.add(Day{Date: d.Date, Lessons: d.Lessons, Missed: d.Missed, Late: d.Late, Excused: d.Excused})
			}
			return &httpapi.One[Summary]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/employees/{id}/attendance", Permission: "staff_attendance:read", Summary: "A teacher or staff member's attendance this year"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Summary], error) {
			q := sqlc.New(req.Tx)
			if _, err := q.GetEmployee(ctx, sqlc.GetEmployeeParams{ID: in.ID, Scope: int32(req.Scope)}); err != nil {
				return nil, err
			}
			rows, err := q.ListStaffDays(ctx, sqlc.ListStaffDaysParams{EmployeeID: in.ID, Scope: int32(req.Scope)})
			out := Summary{Marks: []Day{}}
			for _, d := range rows {
				day := Day{Date: d.Date, Lessons: 1, HalfDay: d.Status == "half_day", Excused: d.Excused}
				if d.Status == "absent" {
					day.Missed = 1
				}
				if d.Status == "late" {
					day.Late = 1
				}
				out.add(day)
			}
			return &httpapi.One[Summary]{Body: out}, err
		})

	type OnDate struct {
		Date string `query:"date" required:"true" format:"date"`
	}
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/staff-attendance", Permission: "staff_attendance:manage", Summary: "Everyone who works at the school, with their mark for a date"},
		func(ctx context.Context, req *httpapi.Request, in *OnDate) (*httpapi.List[StaffRow], error) {
			rows, err := sqlc.New(req.Tx).ListStaffForDay(ctx, in.Date)
			out := []StaffRow{}
			for _, s := range rows {
				out = append(out, StaffRow(s))
			}
			return &httpapi.List[StaffRow]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/staff-attendance", Permission: "staff_attendance:manage", Summary: "Save staff attendance for a date", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			OnDate string `query:"date" required:"true" format:"date"`
			Body   struct {
				Marks []StaffMark `json:"marks" minItems:"1" maxItems:"2000" nullable:"false"`
			}
		}) (*httpapi.None, error) {
			if in.OnDate > people.Today() {
				return nil, huma.Error422UnprocessableEntity("Attendance can't be taken for a future date.")
			}
			q := sqlc.New(req.Tx)
			rows, err := q.ListStaffForDay(ctx, in.OnDate)
			if err != nil {
				return nil, err
			}
			want := map[uuid.UUID]bool{}
			for _, s := range rows {
				want[s.ID] = true
			}
			ids, statuses := []uuid.UUID{}, []string{}
			for _, m := range in.Body.Marks {
				ids, statuses = append(ids, m.ID), append(statuses, m.Status)
			}
			if err := complete(want, ids); err != nil {
				return nil, err
			}
			return nil, q.SaveStaffMarks(ctx, sqlc.SaveStaffMarksParams{SchoolID: req.School, Date: in.OnDate, Employees: ids, Statuses: statuses})
		})
}
