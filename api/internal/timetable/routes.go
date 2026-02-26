// Package timetable holds periods, weekly lessons and cover for teachers who are away.
package timetable

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type PeriodInput struct {
	Name     string `json:"name" minLength:"1" maxLength:"30" pattern:"\\S"`
	StartsAt string `json:"startsAt" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" patternDescription:"a time, such as 09:15"`
	EndsAt   string `json:"endsAt" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" patternDescription:"a time, such as 09:55"`
}
type Period struct {
	ID uuid.UUID `json:"id"`
	PeriodInput
}
type TimetableSection struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Year string    `json:"year"`
}
type Lesson struct {
	ID           uuid.UUID `json:"id"`
	Day          int32     `json:"day" doc:"1 is Monday"`
	PeriodID     uuid.UUID `json:"periodId"`
	AssignmentID uuid.UUID `json:"assignmentId"`
	Subject      string    `json:"subject" doc:"Empty for the class teacher's own time"`
	Teacher      string    `json:"teacher"`
}
type SectionTimetable struct {
	TimetableSection
	Lessons []Lesson `json:"lessons" nullable:"false"`
}
type MyLesson struct {
	Date        string    `json:"date"`
	PeriodID    uuid.UUID `json:"periodId"`
	Period      string    `json:"period"`
	StartsAt    string    `json:"startsAt"`
	EndsAt      string    `json:"endsAt"`
	SectionID   uuid.UUID `json:"sectionId"`
	Section     string    `json:"section"`
	Subject     string    `json:"subject"`
	CoveredBy   string    `json:"coveredBy" doc:"Someone else takes this lesson of yours"`
	CoveringFor string    `json:"coveringFor" doc:"You take this lesson for someone else"`
}
type CoverLesson struct {
	SlotID    uuid.UUID  `json:"slotId"`
	PeriodID  uuid.UUID  `json:"periodId"`
	Period    string     `json:"period"`
	StartsAt  string     `json:"startsAt"`
	Section   string     `json:"section"`
	Subject   string     `json:"subject"`
	Teacher   string     `json:"teacher"`
	Reason    string     `json:"reason" doc:"Why the teacher is away. Empty if they are back"`
	CoverID   *uuid.UUID `json:"coverId,omitempty"`
	Cover     string     `json:"cover"`
	CoverAway string     `json:"coverAway" doc:"Why the covering teacher is away too"`
}
type FreeTeacher struct {
	PeriodID uuid.UUID `json:"periodId"`
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
}
type CoverDay struct {
	Lessons []CoverLesson `json:"lessons" nullable:"false"`
	Free    []FreeTeacher `json:"free" nullable:"false"`
}

type OnDate struct {
	Date string `query:"date" required:"true" format:"date"`
}

func checkTimes(p PeriodInput) error {
	if p.EndsAt <= p.StartsAt {
		return httpapi.Invalid(map[string]string{"endsAt": "must be after the start"})
	}
	return nil
}

func coverKey(slot uuid.UUID, date string) string { return "cover:" + slot.String() + ":" + date }

func Routes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/periods", Permission: "timetable:read", Summary: "The school's periods, in order"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[Period], error) {
			rows, err := sqlc.New(req.Tx).ListPeriods(ctx)
			out := []Period{}
			for _, p := range rows {
				out = append(out, Period{p.ID, PeriodInput{p.Name, p.StartsAt, p.EndsAt}})
			}
			return &httpapi.List[Period]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/periods", Permission: "timetable:manage", Summary: "Add a period", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[PeriodInput]) (*httpapi.One[Period], error) {
			if err := checkTimes(in.Body); err != nil {
				return nil, err
			}
			id, err := sqlc.New(req.Tx).CreatePeriod(ctx, sqlc.CreatePeriodParams{SchoolID: req.School, Name: in.Body.Name, StartsAt: in.Body.StartsAt, EndsAt: in.Body.EndsAt})
			return &httpapi.One[Period]{Body: Period{id, in.Body}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/periods/{id}", Permission: "timetable:manage", Summary: "Change a period's name or times", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body PeriodInput
		}) (*httpapi.None, error) {
			if err := checkTimes(in.Body); err != nil {
				return nil, err
			}
			return httpapi.Changed(sqlc.New(req.Tx).UpdatePeriod(ctx, sqlc.UpdatePeriodParams{ID: in.ID, Name: in.Body.Name, StartsAt: in.Body.StartsAt, EndsAt: in.Body.EndsAt}))
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/periods/{id}", Permission: "timetable:manage", Summary: "Remove a period that has no lessons or attendance", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).DeletePeriod(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/timetable/sections", Permission: "timetable:read", Summary: "Sections whose timetable the caller may see"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[TimetableSection], error) {
			rows, err := sqlc.New(req.Tx).ListTimetableSections(ctx, sqlc.ListTimetableSectionsParams{Scope: int32(req.Scope)})
			out := []TimetableSection{}
			for _, s := range rows {
				out = append(out, TimetableSection(s))
			}
			return &httpapi.List[TimetableSection]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/sections/{id}/timetable", Permission: "timetable:read", Summary: "A section's weekly lessons"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[SectionTimetable], error) {
			q := sqlc.New(req.Tx)
			found, err := q.ListTimetableSections(ctx, sqlc.ListTimetableSectionsParams{SectionID: &in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			if len(found) == 0 {
				return nil, pgx.ErrNoRows
			}
			out := SectionTimetable{TimetableSection(found[0]), []Lesson{}}
			rows, err := q.ListLessons(ctx, in.ID)
			for _, l := range rows {
				out.Lessons = append(out.Lessons, Lesson(l))
			}
			return &httpapi.One[SectionTimetable]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/sections/{id}/timetable", Permission: "timetable:manage", Summary: "Set or clear one lesson", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Day          int32      `json:"day" minimum:"1" maximum:"7"`
				PeriodID     uuid.UUID  `json:"periodId"`
				AssignmentID *uuid.UUID `json:"assignmentId,omitempty" doc:"Who teaches what, from the section's teachers. Leave out to clear the lesson"`
			}
		}) (*httpapi.None, error) {
			q, b := sqlc.New(req.Tx), in.Body
			if b.AssignmentID == nil {
				return nil, q.ClearLesson(ctx, sqlc.ClearLessonParams{SectionID: in.ID, Day: b.Day, PeriodID: b.PeriodID})
			}
			return httpapi.Changed(q.SetLesson(ctx, sqlc.SetLessonParams{SectionID: in.ID, Day: b.Day, PeriodID: b.PeriodID, AssignmentID: *b.AssignmentID}))
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/timetable/mine", Permission: "timetable:read", Summary: "The caller's own lessons for seven days, with cover"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			From string `query:"from" required:"true" format:"date"`
		}) (*httpapi.List[MyLesson], error) {
			rows, err := sqlc.New(req.Tx).ListMyLessons(ctx, in.From)
			out := []MyLesson{}
			for _, l := range rows {
				out = append(out, MyLesson(l))
			}
			return &httpapi.List[MyLesson]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/cover", Permission: "timetable:manage", Summary: "Lessons that need cover on a date, and who is free"},
		func(ctx context.Context, req *httpapi.Request, in *OnDate) (*httpapi.One[CoverDay], error) {
			q := sqlc.New(req.Tx)
			out := CoverDay{[]CoverLesson{}, []FreeTeacher{}}
			rows, err := q.ListCover(ctx, in.Date)
			if err != nil {
				return nil, err
			}
			for _, l := range rows {
				out.Lessons = append(out.Lessons, CoverLesson(l))
			}
			free, err := q.ListFreeTeachers(ctx, in.Date)
			for _, t := range free {
				out.Free = append(out.Free, FreeTeacher(t))
			}
			return &httpapi.One[CoverDay]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/cover/{id}", Permission: "timetable:manage", Summary: "Choose who covers a lesson on a date", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			OnDate
			Body struct {
				EmployeeID uuid.UUID `json:"employeeId"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			free, err := q.ListFreeTeachers(ctx, in.Date)
			if err != nil {
				return nil, err
			}
			// Two people choosing the same teacher at once are stopped by the cover_teacher_free constraint.
			period, err := q.SetCover(ctx, sqlc.SetCoverParams{SlotID: in.ID, Date: in.Date, EmployeeID: in.Body.EmployeeID})
			if err != nil {
				return nil, err
			}
			ok := false
			for _, t := range free {
				ok = ok || t.ID == in.Body.EmployeeID && t.PeriodID == period
			}
			if !ok {
				return nil, huma.Error409Conflict("That teacher isn't free then. Choose someone else.")
			}
			if err := q.WithdrawNotifications(ctx, coverKey(in.ID, in.Date)); err != nil {
				return nil, err
			}
			return nil, q.NotifyCover(ctx, sqlc.NotifyCoverParams{SlotID: in.ID, Date: in.Date})
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/cover/{id}", Permission: "timetable:manage", Summary: "Remove the cover for a lesson", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			OnDate
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if err := q.WithdrawNotifications(ctx, coverKey(in.ID, in.Date)); err != nil {
				return nil, err
			}
			return httpapi.Changed(q.RemoveCover(ctx, sqlc.RemoveCoverParams{SlotID: in.ID, Date: in.Date}))
		})
}
