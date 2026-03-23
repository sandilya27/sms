// Package admissions takes applications from families and turns accepted ones into students.
package admissions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/jobs"
	"github.com/sandilya27/sms/api/internal/people"
)

type AdmissionRow struct {
	ID          uuid.UUID  `json:"id"`
	Number      string     `json:"number"`
	Name        string     `json:"name"`
	Class       string     `json:"class"`
	Guardian    string     `json:"guardian"`
	Phone       string     `json:"phone"`
	Status      string     `json:"status" enum:"new,review,interview,waitlist,offered,enrolled,rejected,withdrawn"`
	InterviewAt *time.Time `json:"interviewAt"`
	OfferUntil  string     `json:"offerUntil"`
	CreatedAt   time.Time  `json:"createdAt"`
}
type AdmissionPage struct {
	Total        int64          `json:"total"`
	Applications []AdmissionRow `json:"applications" nullable:"false"`
}
type ClassSeats struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Seats    int64     `json:"seats" doc:"In all the class's sections"`
	Students int64     `json:"students" doc:"Already placed"`
	Offered  int64     `json:"offered" doc:"Offers not taken up yet"`
	Waiting  int64     `json:"waiting" doc:"Applications not decided yet"`
}
type AdmissionEvent struct {
	ID        uuid.UUID `json:"id"`
	Status    string    `json:"status" enum:"new,review,interview,waitlist,offered,enrolled,rejected,withdrawn,note"`
	Message   string    `json:"message" doc:"The family can see this"`
	Note      string    `json:"note" doc:"Only the school can see this"`
	By        string    `json:"by" doc:"Empty for the family"`
	CreatedAt time.Time `json:"createdAt"`
}
type Admission struct {
	ID      uuid.UUID `json:"id"`
	Number  string    `json:"number"`
	YearID  uuid.UUID `json:"yearId"`
	Year    string    `json:"year"`
	ClassID uuid.UUID `json:"classId"`
	Class   string    `json:"class"`
	people.Applicant
	Online      bool             `json:"online" doc:"Sent by the family"`
	Status      string           `json:"status" enum:"new,review,interview,waitlist,offered,enrolled,rejected,withdrawn"`
	InterviewAt *time.Time       `json:"interviewAt"`
	OfferUntil  string           `json:"offerUntil"`
	StudentID   *uuid.UUID       `json:"studentId" doc:"Set once enrolled"`
	CreatedAt   time.Time        `json:"createdAt"`
	Events      []AdmissionEvent `json:"events" nullable:"false"`
}
type AdmissionClass struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type AdmissionForm struct {
	Year    string           `json:"year" doc:"Empty when the school isn't taking applications"`
	Classes []AdmissionClass `json:"classes" nullable:"false"`
}
type AdmissionSent struct {
	Number string `json:"number"`
}
type AdmissionProgress struct {
	Number      string     `json:"number"`
	Name        string     `json:"name"`
	Class       string     `json:"class"`
	Year        string     `json:"year"`
	Status      string     `json:"status" enum:"new,review,interview,waitlist,offered,enrolled,rejected,withdrawn"`
	InterviewAt *time.Time `json:"interviewAt"`
	OfferUntil  string     `json:"offerUntil"`
	Message     string     `json:"message"`
	CreatedAt   time.Time  `json:"createdAt"`
}

var closed = []string{"enrolled", "rejected", "withdrawn"}

func Routes(r httpapi.Router, queue *jobs.Client) {
	publicRoutes(r)
	officeRoutes(r, queue)
}

// Add saves an application with its first event, and tells the school if a family sent it.
func Add(ctx context.Context, q *sqlc.Queries, school, year, class uuid.UUID, a people.Applicant, online bool) (uuid.UUID, string, error) {
	n, err := q.TakeNumbers(ctx, sqlc.TakeNumbersParams{SchoolID: school, Name: "application", N: 1})
	if err != nil {
		return uuid.Nil, "", err
	}
	number := fmt.Sprintf("APP-%05d", n)
	id, err := q.CreateAdmission(ctx, sqlc.CreateAdmissionParams{SchoolID: school, Number: number, YearID: year, ClassID: class, Name: a.Name, DateOfBirth: a.DateOfBirth, Gender: a.Gender,
		Address: a.Address, PreviousSchool: a.PreviousSchool, Guardian: a.Guardian, Relation: a.Relation, Phone: a.Phone, Email: a.Email, Online: online})
	if err != nil {
		return id, number, err
	}
	if _, err = q.AddAdmissionEvent(ctx, sqlc.AddAdmissionEventParams{SchoolID: school, ApplicationID: id, Status: "new"}); err == nil && online {
		err = q.NotifyAdmission(ctx, id)
	}
	return id, number, err
}

// publicRoutes are for families, who have no account. Each works inside the one school its code names.
func publicRoutes(r httpapi.Router) {
	limits := auth.Service{Pool: r.Pool}
	limit := func(ctx context.Context, key string, n int32) error {
		if ok, err := limits.Allow(ctx, key, n); err != nil {
			return err
		} else if !ok {
			return huma.Error429TooManyRequests("Too many tries from here. Wait 15 minutes and try again.")
		}
		return nil
	}
	inSchool := func(ctx context.Context, req *httpapi.Request, code, action string, fn func(*sqlc.Queries, uuid.UUID) error) error {
		var school *uuid.UUID
		if err := r.Pool.QueryRow(ctx, `select find_school_id($1)`, code).Scan(&school); err != nil {
			return err
		}
		if school == nil {
			return huma.Error404NotFound("No school uses that address.")
		}
		return db.WithTenant(ctx, r.Pool, *school, db.Actor{RequestID: req.RequestID, Action: action}, func(tx pgx.Tx) error { return fn(sqlc.New(tx), *school) })
	}
	type Code struct {
		Code string `path:"code" maxLength:"30"`
	}

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/schools/{code}/admissions", Permission: httpapi.Public, Summary: "The year and classes families can apply for"},
		func(ctx context.Context, req *httpapi.Request, in *Code) (*httpapi.One[AdmissionForm], error) {
			out := AdmissionForm{Classes: []AdmissionClass{}}
			err := inSchool(ctx, req, in.Code, "admission.form", func(q *sqlc.Queries, _ uuid.UUID) error {
				year, err := q.AdmissionsYear(ctx)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				if err != nil {
					return err
				}
				out.Year = year.Name
				classes, err := q.ListAdmissionSeats(ctx, year.ID)
				for _, c := range classes {
					out.Classes = append(out.Classes, AdmissionClass{c.ID, c.Name})
				}
				return err
			})
			return &httpapi.One[AdmissionForm]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/schools/{code}/admissions", Permission: httpapi.Public, Summary: "Apply for a place at a school", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Code
			Body struct {
				people.Applicant
				ClassID uuid.UUID `json:"classId"`
				Agreed  bool      `json:"agreed" doc:"The parent or guardian lets the school keep these details for this application"`
			}
		}) (*httpapi.One[AdmissionSent], error) {
			if err := limit(ctx, "admission-ip:"+req.IP, 20); err != nil {
				return nil, err
			}
			bad := in.Body.Check()
			if !in.Body.Agreed {
				bad["agreed"] = "is needed before the school can take this application"
			}
			if err := httpapi.Invalid(bad); err != nil {
				return nil, err
			}
			var out AdmissionSent
			err := inSchool(ctx, req, in.Code.Code, "admission.applied", func(q *sqlc.Queries, school uuid.UUID) error {
				year, err := q.AdmissionsYear(ctx)
				if errors.Is(err, pgx.ErrNoRows) {
					return huma.Error409Conflict("This school isn't taking applications now.")
				}
				if err == nil {
					_, out.Number, err = Add(ctx, q, school, year.ID, in.Body.ClassID, in.Body.Applicant, true)
				}
				return err
			})
			return &httpapi.One[AdmissionSent]{Body: out}, err
		})

	// A POST, so the mobile number never reaches an address bar or a log.
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/schools/{code}/admissions/progress", Permission: httpapi.Public, Summary: "How an application is going, for its family"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Code
			Body struct {
				Number string `json:"number" minLength:"1" maxLength:"20"`
				Phone  string `json:"phone" minLength:"1" maxLength:"20"`
			}
		}) (*httpapi.One[AdmissionProgress], error) {
			number := strings.ToUpper(strings.TrimSpace(in.Body.Number))
			if err := limit(ctx, "admission-check-ip:"+req.IP, 30); err != nil {
				return nil, err
			}
			// Also by application, so guessing its mobile number from many addresses gets nowhere.
			if err := limit(ctx, "admission-check:"+strings.ToLower(in.Code.Code)+"/"+number, 10); err != nil {
				return nil, err
			}
			phone, _ := people.Phone(in.Body.Phone)
			var a sqlc.FindAdmissionRow
			err := inSchool(ctx, req, in.Code.Code, "admission.checked", func(q *sqlc.Queries, _ uuid.UUID) (err error) {
				a, err = q.FindAdmission(ctx, sqlc.FindAdmissionParams{Phone: phone, Number: number})
				return err
			})
			if errors.Is(err, pgx.ErrNoRows) {
				err = huma.Error404NotFound("No application has that number and mobile number. Check both and try again.")
			}
			return &httpapi.One[AdmissionProgress]{Body: AdmissionProgress(a)}, err
		})
}

func officeRoutes(r httpapi.Router, queue *jobs.Client) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/admissions", Permission: "admissions:read", Summary: "Find applications for a year, newest first"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			YearID  string `query:"yearId" format:"uuid" required:"true"`
			ClassID string `query:"classId" format:"uuid"`
			Status  string `query:"status" enum:"open,new,review,interview,waitlist,offered,enrolled,rejected,withdrawn"`
			Search  string `query:"search" maxLength:"100" doc:"A child's or guardian's name, a mobile number or an exact application number"`
			Page    int32  `query:"page" default:"1" minimum:"1" maximum:"10000"`
		}) (*httpapi.One[AdmissionPage], error) {
			p := sqlc.ListAdmissionsParams{Status: in.Status, Search: strings.TrimSpace(in.Search), Skip: (in.Page - 1) * 50}
			var err error
			if p.YearID, err = uuid.Parse(in.YearID); err != nil {
				return nil, pgx.ErrNoRows
			}
			if in.ClassID != "" {
				id, err := uuid.Parse(in.ClassID)
				if err != nil {
					return nil, pgx.ErrNoRows
				}
				p.ClassID = &id
			}
			rows, err := sqlc.New(req.Tx).ListAdmissions(ctx, p)
			out := AdmissionPage{Applications: []AdmissionRow{}}
			for _, a := range rows {
				out.Total = a.Total
				out.Applications = append(out.Applications, AdmissionRow{a.ID, a.Number, a.Name, a.Class, a.Guardian, a.Phone, a.Status, a.InterviewAt, a.OfferUntil, a.CreatedAt})
			}
			return &httpapi.One[AdmissionPage]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/academic-years/{id}/admission-seats", Permission: "admissions:read", Summary: "Seats and applications in each class of a year"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.List[ClassSeats], error) {
			rows, err := sqlc.New(req.Tx).ListAdmissionSeats(ctx, in.ID)
			out := []ClassSeats{}
			for _, c := range rows {
				out = append(out, ClassSeats(c))
			}
			return &httpapi.List[ClassSeats]{Body: out}, err
		})

	type Opening struct {
		YearID *uuid.UUID `json:"yearId" doc:"The year families can apply for on the school's own page. Null when closed"`
	}
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/admissions/opening", Permission: "admissions:read", Summary: "Whether families can apply now"},
		func(ctx context.Context, req *httpapi.Request, _ *struct{}) (*httpapi.One[Opening], error) {
			year, err := sqlc.New(req.Tx).AdmissionsYear(ctx)
			if errors.Is(err, pgx.ErrNoRows) {
				return &httpapi.One[Opening]{}, nil
			}
			return &httpapi.One[Opening]{Body: Opening{&year.ID}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/admissions/opening", Permission: "admissions:decide", Summary: "Open the public form for a year, or close it", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[Opening]) (*httpapi.None, error) {
			return nil, sqlc.New(req.Tx).OpenAdmissions(ctx, in.Body.YearID)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/admissions", Permission: "admissions:manage", Summary: "Add an application made on paper or by phone", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				people.Applicant
				YearID  uuid.UUID `json:"yearId"`
				ClassID uuid.UUID `json:"classId"`
			}
		}) (*httpapi.One[people.Created], error) {
			if err := httpapi.Invalid(in.Body.Check()); err != nil {
				return nil, err
			}
			id, _, err := Add(ctx, sqlc.New(req.Tx), req.School, in.Body.YearID, in.Body.ClassID, in.Body.Applicant, false)
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/admissions/{id}", Permission: "admissions:read", Summary: "An application and everything that has happened to it"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Admission], error) {
			q := sqlc.New(req.Tx)
			a, err := q.GetAdmission(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := Admission{ID: a.ID, Number: a.Number, YearID: a.YearID, Year: a.Year, ClassID: a.ClassID, Class: a.Class, Applicant: applicant(a),
				Online: a.Online, Status: a.Status, InterviewAt: a.InterviewAt, OfferUntil: a.OfferUntil, StudentID: a.StudentID, CreatedAt: a.CreatedAt, Events: []AdmissionEvent{}}
			events, err := q.ListAdmissionEvents(ctx, in.ID)
			for _, e := range events {
				out.Events = append(out.Events, AdmissionEvent(e))
			}
			return &httpapi.One[Admission]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/admissions/{id}", Permission: "admissions:manage", Summary: "Correct an application's details", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				people.Applicant
				ClassID uuid.UUID `json:"classId"`
			}
		}) (*httpapi.None, error) {
			b := &in.Body
			if err := httpapi.Invalid(b.Check()); err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			a, err := lock(ctx, q, in.ID)
			if err != nil {
				return nil, err
			}
			if a.Status == "enrolled" {
				return nil, huma.Error409Conflict("This child is a student now. Change their details on their own page.")
			}
			return nil, q.UpdateAdmission(ctx, sqlc.UpdateAdmissionParams{ID: in.ID, ClassID: b.ClassID, Name: b.Name, DateOfBirth: b.DateOfBirth, Gender: b.Gender, Address: b.Address,
				PreviousSchool: b.PreviousSchool, Guardian: b.Guardian, Relation: b.Relation, Phone: b.Phone, Email: b.Email})
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/admissions/{id}/status", Permission: "admissions:manage", Summary: "Move an application on, and email the family if they gave an address", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Status      string     `json:"status" enum:"review,interview,waitlist,offered,rejected,withdrawn"`
				InterviewAt *time.Time `json:"interviewAt,omitempty" doc:"Needed for an interview"`
				OfferUntil  string     `json:"offerUntil,omitempty" doc:"Needed for an offer"`
				Message     string     `json:"message,omitempty" maxLength:"500" doc:"The family sees this"`
				Note        string     `json:"note,omitempty" maxLength:"500" doc:"Only the school sees this"`
			}
		}) (*httpapi.None, error) {
			b, q := in.Body, sqlc.New(req.Tx)
			if (b.Status == "offered" || b.Status == "rejected") && req.Person.Scope("admissions:decide") == access.None {
				return nil, huma.Error403Forbidden("Only a School Admin or Principal can offer a place or turn one down.")
			}
			bad := map[string]string{}
			if b.Status == "interview" && (b.InterviewAt == nil || b.InterviewAt.Before(time.Now().AddDate(0, 0, -1)) || b.InterviewAt.After(time.Now().AddDate(1, 0, 0))) {
				bad["interviewAt"] = "must be a day and time in the coming year"
			}
			if _, err := time.Parse(time.DateOnly, b.OfferUntil); b.Status == "offered" && (err != nil || b.OfferUntil < people.Today()) {
				bad["offerUntil"] = "must be today or later"
			}
			if err := httpapi.Invalid(bad); err != nil {
				return nil, err
			}
			a, err := lock(ctx, q, in.ID)
			if err != nil {
				return nil, err
			}
			if a.Status == "enrolled" {
				return nil, huma.Error409Conflict("This child is already a student.")
			}
			if slices.Contains(closed, a.Status) && b.Status != "review" {
				return nil, huma.Error409Conflict("This application is closed. Open it again first.")
			}
			if err := q.SetAdmissionStatus(ctx, sqlc.SetAdmissionStatusParams{ID: in.ID, Status: b.Status, InterviewAt: b.InterviewAt, OfferUntil: b.OfferUntil}); err != nil {
				return nil, err
			}
			event, err := q.AddAdmissionEvent(ctx, sqlc.AddAdmissionEventParams{SchoolID: req.School, ApplicationID: in.ID, Status: b.Status, Message: strings.TrimSpace(b.Message), Note: strings.TrimSpace(b.Note)})
			if err != nil || a.Email == "" || b.Status == "withdrawn" || b.Status == "review" && b.Message == "" {
				return nil, err // nothing the family needs to hear
			}
			_, err = queue.InsertTx(ctx, req.Tx, jobs.AdmissionEmail{SchoolID: req.School, EventID: event}, nil)
			return nil, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/admissions/{id}/notes", Permission: "admissions:manage", Summary: "Add a private note", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Note string `json:"note" minLength:"1" maxLength:"500" pattern:"\\S" patternDescription:"a note"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := lock(ctx, q, in.ID); err != nil {
				return nil, err
			}
			_, err := q.AddAdmissionEvent(ctx, sqlc.AddAdmissionEventParams{SchoolID: req.School, ApplicationID: in.ID, Status: "note", Note: strings.TrimSpace(in.Body.Note)})
			return nil, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/admissions/{id}/enrol", Permission: "admissions:manage", Summary: "Make a student from an accepted offer", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				AdmissionNo string    `json:"admissionNo"`
				AdmittedOn  string    `json:"admittedOn"`
				SectionID   uuid.UUID `json:"sectionId"`
			}
		}) (*httpapi.One[people.Created], error) {
			q := sqlc.New(req.Tx)
			a, err := lock(ctx, q, in.ID)
			if err != nil {
				return nil, err
			}
			if a.Status != "offered" {
				return nil, huma.Error409Conflict("Offer a place first.")
			}
			section, err := q.LockSection(ctx, in.Body.SectionID)
			if err != nil {
				return nil, err
			}
			if section.YearID != a.YearID {
				return nil, httpapi.Invalid(map[string]string{"sectionId": "must be in " + a.Year + ", the year they applied for"})
			}
			student, err := people.Admit(ctx, q, req.School, applicant(a), in.Body.AdmissionNo, in.Body.AdmittedOn, in.Body.SectionID)
			if err != nil {
				return nil, err
			}
			if err := q.SetAdmissionStatus(ctx, sqlc.SetAdmissionStatusParams{ID: in.ID, Status: "enrolled", StudentID: &student}); err != nil {
				return nil, err
			}
			_, err = q.AddAdmissionEvent(ctx, sqlc.AddAdmissionEventParams{SchoolID: req.School, ApplicationID: in.ID, Status: "enrolled"})
			return &httpapi.One[people.Created]{Body: people.Created{ID: student}}, err
		})
}

// lock holds an application and only then reads it.
func lock(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (a sqlc.GetAdmissionRow, err error) {
	if err = q.LockAdmission(ctx, id); err != nil {
		return a, err
	}
	return q.GetAdmission(ctx, id)
}

func applicant(a sqlc.GetAdmissionRow) people.Applicant {
	return people.Applicant{Name: a.Name, DateOfBirth: a.DateOfBirth, Gender: a.Gender, Address: a.Address, PreviousSchool: a.PreviousSchool,
		Guardian: a.Guardian, Relation: a.Relation, Phone: a.Phone, Email: a.Email}
}
