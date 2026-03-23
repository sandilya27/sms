// Package people holds students, guardians, teachers and staff.
package people

import (
	"context"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type ListInput struct {
	Search string `query:"search" maxLength:"100"`
	Left   bool   `query:"left" doc:"Show people who have left instead"`
	Page   int32  `query:"page" minimum:"1" maximum:"10000" default:"1"`
}

func (l ListInput) skip() int32 { return (l.Page - 1) * 50 }

type StudentRow struct {
	ID          uuid.UUID `json:"id"`
	AdmissionNo string    `json:"admissionNo"`
	Name        string    `json:"name"`
	Section     string    `json:"section"`
}
type StudentPage struct {
	Total    int64        `json:"total"`
	Students []StudentRow `json:"students" nullable:"false"`
}
type Enrollment struct {
	SectionID uuid.UUID `json:"sectionId"`
	Year      string    `json:"year"`
	Section   string    `json:"section"`
	IsOpen    bool      `json:"open" doc:"The year has not finished"`
}
type Guardian struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Relation  string    `json:"relation"`
	CanSignIn bool      `json:"canSignIn"`
	Invited   bool      `json:"invited"`
}
type Student struct {
	ID uuid.UUID `json:"id"`
	StudentInput
	CanSignIn   bool         `json:"canSignIn"`
	Enrollments []Enrollment `json:"enrollments" nullable:"false"`
	Guardians   []Guardian   `json:"guardians" nullable:"false"`
}

type EmployeeRow struct {
	ID         uuid.UUID `json:"id"`
	EmployeeNo string    `json:"employeeNo"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"`
	JobTitle   string    `json:"jobTitle"`
}
type EmployeePage struct {
	Total     int64         `json:"total"`
	Employees []EmployeeRow `json:"employees" nullable:"false"`
}
type Employee struct {
	ID uuid.UUID `json:"id"`
	EmployeeInput
	CanSignIn bool `json:"canSignIn"`
	Invited   bool `json:"invited"`
}
type Created struct {
	ID uuid.UUID `json:"id"`
}

// checkSeats runs after q.LockSection, so two people can't take the last seat.
func checkSeats(ctx context.Context, q *sqlc.Queries, section uuid.UUID, capacity int32) error {
	n, err := q.CountSeats(ctx, section)
	if err == nil && n > int64(capacity) {
		return huma.Error409Conflict(fmt.Sprintf("That section is full. It has %d seats.", capacity))
	}
	return err
}

func enroll(ctx context.Context, q *sqlc.Queries, school, student, section uuid.UUID) error {
	s, err := q.LockSection(ctx, section)
	if err != nil {
		return err
	}
	if err := q.Enroll(ctx, sqlc.EnrollParams{SchoolID: school, StudentID: student, YearID: s.YearID, SectionID: section}); err != nil {
		return err
	}
	return checkSeats(ctx, q, section, s.Capacity)
}

func saveGuardian(ctx context.Context, q *sqlc.Queries, school, student uuid.UUID, g GuardianInput) error {
	id, err := q.SaveGuardian(ctx, sqlc.SaveGuardianParams{SchoolID: school, Name: g.Name, Phone: g.Phone, Email: g.Email})
	if err != nil {
		return err
	}
	if err := q.LinkGuardian(ctx, sqlc.LinkGuardianParams{SchoolID: school, StudentID: student, GuardianID: id, Relation: g.Relation}); err != nil {
		return err
	}
	return q.WithdrawStaleInvitations(ctx) // a corrected email must not leave the old link working
}

// Admit makes a student from an accepted application, with a place in a section and one guardian.
func Admit(ctx context.Context, q *sqlc.Queries, school uuid.UUID, a Applicant, admissionNo, admittedOn string, section uuid.UUID) (uuid.UUID, error) {
	s := StudentInput{AdmissionNo: admissionNo, Name: a.Name, DateOfBirth: a.DateOfBirth, Gender: a.Gender, Address: a.Address, AdmittedOn: admittedOn}
	if err := httpapi.Invalid(s.check()); err != nil {
		return uuid.Nil, err
	}
	id, err := q.CreateStudent(ctx, studentParams(school, s))
	if err != nil {
		return id, err
	}
	if err := enroll(ctx, q, school, id, section); err != nil {
		return id, err
	}
	g := GuardianInput{Name: a.Guardian, Phone: a.Phone, Email: a.Email, Relation: a.Relation}
	// Anyone can fill in the public form, so it must not change the email a known guardian is invited at.
	if known, err := q.GuardianHasEmail(ctx, sqlc.GuardianHasEmailParams{Phone: g.Phone, Name: g.Name}); err != nil {
		return id, err
	} else if known {
		g.Email = ""
	}
	return id, saveGuardian(ctx, q, school, id, g)
}

func studentParams(school uuid.UUID, s StudentInput) sqlc.CreateStudentParams {
	return sqlc.CreateStudentParams{SchoolID: school, AdmissionNo: s.AdmissionNo, Name: s.Name, Gender: s.Gender, Address: s.Address,
		DateOfBirth: s.DateOfBirth, AdmittedOn: s.AdmittedOn, LeftOn: s.LeftOn}
}

func employeeParams(school uuid.UUID, e EmployeeInput) sqlc.CreateEmployeeParams {
	return sqlc.CreateEmployeeParams{SchoolID: school, EmployeeNo: e.EmployeeNo, Name: e.Name, Kind: e.Kind, JobTitle: e.JobTitle,
		Phone: e.Phone, Email: e.Email, JoinedOn: e.JoinedOn, LeftOn: e.LeftOn}
}

func Routes(r httpapi.Router) {
	promotionRoutes(r)
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/students", Permission: "students:read", Summary: "List students"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			ListInput
			Section string `query:"section" format:"uuid" doc:"Only this section's students"`
		}) (*httpapi.One[StudentPage], error) {
			p := sqlc.ListStudentsParams{Scope: int32(req.Scope), Search: strings.TrimSpace(in.Search), HasLeft: in.Left, Skip: in.skip()}
			if in.Section != "" {
				id, err := uuid.Parse(in.Section)
				if err != nil {
					return nil, huma.Error422UnprocessableEntity("The section is not valid.")
				}
				p.SectionID = &id
			}
			rows, err := sqlc.New(req.Tx).ListStudents(ctx, p)
			if err != nil {
				return nil, err
			}
			page := StudentPage{Students: []StudentRow{}}
			for _, s := range rows {
				page.Total = s.Total
				page.Students = append(page.Students, StudentRow{s.ID, s.AdmissionNo, s.Name, s.Section})
			}
			return &httpapi.One[StudentPage]{Body: page}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/students/{id}", Permission: "students:read", Summary: "One student, with guardians and classes"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Student], error) {
			q := sqlc.New(req.Tx)
			s, err := q.GetStudent(ctx, sqlc.GetStudentParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			out := Student{ID: s.ID, StudentInput: StudentInput{s.AdmissionNo, s.Name, s.DateOfBirth, s.Gender, s.Address, s.AdmittedOn, s.LeftOn},
				CanSignIn: s.CanSignIn, Enrollments: []Enrollment{}, Guardians: []Guardian{}}
			classes, err := q.ListEnrollments(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			for _, e := range classes {
				out.Enrollments = append(out.Enrollments, Enrollment(e))
			}
			guardians, err := q.ListGuardians(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			for _, g := range guardians {
				out.Guardians = append(out.Guardians, Guardian(g))
			}
			return &httpapi.One[Student]{Body: out}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/students", Permission: "students:manage", Summary: "Add a student", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				StudentInput
				SectionID *uuid.UUID `json:"sectionId,omitempty"`
			}
		}) (*httpapi.One[Created], error) {
			if err := httpapi.Invalid(in.Body.check()); err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			id, err := q.CreateStudent(ctx, studentParams(req.School, in.Body.StudentInput))
			if err == nil && in.Body.SectionID != nil {
				err = enroll(ctx, q, req.School, id, *in.Body.SectionID)
			}
			return &httpapi.One[Created]{Body: Created{id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/students/{id}", Permission: "students:manage", Summary: "Change a student's details", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body StudentInput
		}) (*httpapi.None, error) {
			if err := httpapi.Invalid(in.Body.check()); err != nil {
				return nil, err
			}
			q, s := sqlc.New(req.Tx), in.Body
			if _, err := httpapi.Changed(q.UpdateStudent(ctx, sqlc.UpdateStudentParams{ID: in.ID, AdmissionNo: s.AdmissionNo, Name: s.Name, Gender: s.Gender,
				Address: s.Address, DateOfBirth: s.DateOfBirth, AdmittedOn: s.AdmittedOn, LeftOn: s.LeftOn})); err != nil {
				return nil, err
			}
			if s.LeftOn != "" {
				return nil, q.RemoveStudentRole(ctx, in.ID)
			}
			// A student who comes back may find the seat taken.
			classes, err := q.ListEnrollments(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			for _, e := range classes {
				if !e.IsOpen {
					continue
				}
				section, err := q.LockSection(ctx, e.SectionID)
				if err != nil {
					return nil, err
				}
				if err := checkSeats(ctx, q, e.SectionID, section.Capacity); err != nil {
					return nil, err
				}
			}
			return nil, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/students/{id}/section", Permission: "students:manage", Summary: "Place a student in a section for its year", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				SectionID uuid.UUID `json:"sectionId"`
			}
		}) (*httpapi.None, error) {
			return nil, enroll(ctx, sqlc.New(req.Tx), req.School, in.ID, in.Body.SectionID)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/students/{id}/guardians", Permission: "students:manage", Summary: "Add a guardian", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body GuardianInput
		}) (*httpapi.None, error) {
			if err := httpapi.Invalid(in.Body.check()); err != nil {
				return nil, err
			}
			return nil, saveGuardian(ctx, sqlc.New(req.Tx), req.School, in.ID, in.Body)
		})

	type GuardianOf struct {
		httpapi.ByID
		Guardian uuid.UUID `path:"guardian"`
	}
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/students/{id}/guardians/{guardian}", Permission: "students:manage", Summary: "Change a guardian", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			GuardianOf
			Body GuardianInput
		}) (*httpapi.None, error) {
			g := in.Body
			if err := httpapi.Invalid(g.check()); err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			if _, err := httpapi.Changed(q.UpdateGuardian(ctx, sqlc.UpdateGuardianParams{ID: in.Guardian, Name: g.Name, Phone: g.Phone, Email: g.Email})); err != nil {
				return nil, err
			}
			if err := q.LinkGuardian(ctx, sqlc.LinkGuardianParams{SchoolID: req.School, StudentID: in.ID, GuardianID: in.Guardian, Relation: g.Relation}); err != nil {
				return nil, err
			}
			return nil, q.WithdrawStaleInvitations(ctx)
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/students/{id}/guardians/{guardian}", Permission: "students:manage", Summary: "Remove a guardian from a student", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *GuardianOf) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).UnlinkGuardian(ctx, sqlc.UnlinkGuardianParams{StudentID: in.ID, GuardianID: in.Guardian}))
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/employees", Permission: "employees:read", Summary: "List teachers and staff"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			ListInput
			Kind string `query:"kind" enum:",teacher,staff"`
		}) (*httpapi.One[EmployeePage], error) {
			rows, err := sqlc.New(req.Tx).ListEmployees(ctx, sqlc.ListEmployeesParams{Scope: int32(req.Scope), Search: strings.TrimSpace(in.Search),
				Kind: in.Kind, HasLeft: in.Left, Skip: in.skip()})
			if err != nil {
				return nil, err
			}
			page := EmployeePage{Employees: []EmployeeRow{}}
			for _, e := range rows {
				page.Total = e.Total
				page.Employees = append(page.Employees, EmployeeRow{e.ID, e.EmployeeNo, e.Name, e.Kind, e.JobTitle})
			}
			return &httpapi.One[EmployeePage]{Body: page}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/employees/{id}", Permission: "employees:read", Summary: "One teacher or staff member"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Employee], error) {
			e, err := sqlc.New(req.Tx).GetEmployee(ctx, sqlc.GetEmployeeParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			return &httpapi.One[Employee]{Body: Employee{e.ID, EmployeeInput{e.EmployeeNo, e.Name, e.Kind, e.JobTitle, e.Phone, e.Email, e.JoinedOn, e.LeftOn},
				e.UserID != nil, e.Invited}}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/employees", Permission: "employees:manage", Summary: "Add a teacher or staff member", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[EmployeeInput]) (*httpapi.One[Created], error) {
			if err := httpapi.Invalid(in.Body.check()); err != nil {
				return nil, err
			}
			id, err := sqlc.New(req.Tx).CreateEmployee(ctx, employeeParams(req.School, in.Body))
			return &httpapi.One[Created]{Body: Created{id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/employees/{id}", Permission: "employees:manage", Summary: "Change a teacher or staff member. Marking them as left ends their access", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body EmployeeInput
		}) (*httpapi.None, error) {
			e := in.Body
			if err := httpapi.Invalid(e.check()); err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			user, err := q.UpdateEmployee(ctx, sqlc.UpdateEmployeeParams{ID: in.ID, EmployeeNo: e.EmployeeNo, Name: e.Name, Kind: e.Kind,
				JobTitle: e.JobTitle, Phone: e.Phone, Email: e.Email, JoinedOn: e.JoinedOn, LeftOn: e.LeftOn})
			if err != nil {
				return nil, err
			}
			if err := q.WithdrawStaleInvitations(ctx); err != nil || user == nil || e.LeftOn == "" {
				return nil, err
			}
			if err := q.LockSchool(ctx, req.School); err != nil { // one admin check at a time
				return nil, err
			}
			admin, err := q.IsAdmin(ctx, *user)
			if err != nil {
				return nil, err
			}
			if admin && req.Person.Scope("roles:manage") == access.None {
				return nil, huma.Error403Forbidden("Only a School Admin can do this, because it removes another admin's access.")
			}
			if err := q.RemoveStaffRoles(ctx, *user); err != nil {
				return nil, err
			}
			return nil, KeepAnAdmin(ctx, q)
		})

	importRoutes(r)
}

// KeepAnAdmin fails if a change left the school with nobody to run it. Lock the school first.
func KeepAnAdmin(ctx context.Context, q *sqlc.Queries) error {
	n, err := q.CountAdmins(ctx)
	if err == nil && n == 0 {
		return huma.Error409Conflict("The school needs at least one School Admin. Invite another one first.")
	}
	return err
}
