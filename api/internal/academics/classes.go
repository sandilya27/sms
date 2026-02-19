package academics

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type Named struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type Section struct {
	ID           uuid.UUID `json:"id"`
	YearID       uuid.UUID `json:"yearId"`
	ClassID      uuid.UUID `json:"classId"`
	ClassName    string    `json:"className"`
	Name         string    `json:"name"`
	Capacity     int32     `json:"capacity"`
	YearName     string    `json:"yearName"`
	Students     int64     `json:"students"`
	ClassTeacher string    `json:"classTeacher"`
}
type Assignment struct {
	ID         uuid.UUID `json:"id"`
	Subject    string    `json:"subject" doc:"Empty for the class teacher"`
	EmployeeID uuid.UUID `json:"employeeId"`
	Teacher    string    `json:"teacher"`
}
type SectionDetail struct {
	Section
	Teachers []Assignment `json:"teachers" nullable:"false"`
}

type nameInput struct {
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"40" pattern:"\\S"`
	}
}

func changed(n int64, err error) (*httpapi.None, error) {
	if err == nil && n == 0 {
		err = pgx.ErrNoRows
	}
	return nil, err
}

func classRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/classes", Permission: "classes:read", Summary: "List classes, such as Class 5"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[Named], error) {
			rows, err := sqlc.New(req.Tx).ListClasses(ctx)
			out := []Named{}
			for _, c := range rows {
				out = append(out, Named(c))
			}
			return &httpapi.List[Named]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/classes", Permission: "classes:manage", Summary: "Add a class", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *nameInput) (*httpapi.One[Named], error) {
			id, err := sqlc.New(req.Tx).CreateClass(ctx, sqlc.CreateClassParams{SchoolID: req.School, Name: in.Body.Name})
			return &httpapi.One[Named]{Body: Named{id, in.Body.Name}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/classes/{id}", Permission: "classes:manage", Summary: "Remove a class that has no sections", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return changed(sqlc.New(req.Tx).DeleteClass(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/subjects", Permission: "classes:read", Summary: "List subjects"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[Named], error) {
			rows, err := sqlc.New(req.Tx).ListSubjects(ctx)
			out := []Named{}
			for _, s := range rows {
				out = append(out, Named(s))
			}
			return &httpapi.List[Named]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/subjects", Permission: "classes:manage", Summary: "Add a subject", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *nameInput) (*httpapi.One[Named], error) {
			id, err := sqlc.New(req.Tx).CreateSubject(ctx, sqlc.CreateSubjectParams{SchoolID: req.School, Name: in.Body.Name})
			return &httpapi.One[Named]{Body: Named{id, in.Body.Name}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/subjects/{id}", Permission: "classes:manage", Summary: "Remove a subject nobody teaches", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return changed(sqlc.New(req.Tx).DeleteSubject(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/academic-years/{id}/sections", Permission: "classes:read", Summary: "List a year's sections"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.List[Section], error) {
			rows, err := sqlc.New(req.Tx).ListSections(ctx, sqlc.ListSectionsParams{YearID: &in.ID, Scope: int32(req.Scope)})
			out := []Section{}
			for _, s := range rows {
				out = append(out, Section(s))
			}
			return &httpapi.List[Section]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/sections/{id}", Permission: "classes:read", Summary: "One section and its teachers"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[SectionDetail], error) {
			q := sqlc.New(req.Tx)
			rows, err := q.ListSections(ctx, sqlc.ListSectionsParams{SectionID: &in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			if len(rows) == 0 {
				return nil, pgx.ErrNoRows
			}
			out := SectionDetail{Section(rows[0]), []Assignment{}}
			teachers, err := q.ListAssignments(ctx, in.ID)
			for _, t := range teachers {
				out.Teachers = append(out.Teachers, Assignment(t))
			}
			return &httpapi.One[SectionDetail]{Body: out}, err
		})

	type SectionInput struct {
		Name     string `json:"name" minLength:"1" maxLength:"20" pattern:"\\S"`
		Capacity int32  `json:"capacity" minimum:"1" maximum:"500"`
	}
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/sections", Permission: "classes:manage", Summary: "Add a section to a class for one year", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				SectionInput
				YearID  uuid.UUID `json:"yearId"`
				ClassID uuid.UUID `json:"classId"`
			}
		}) (*httpapi.One[Named], error) {
			b := in.Body
			id, err := sqlc.New(req.Tx).CreateSection(ctx, sqlc.CreateSectionParams{SchoolID: req.School, YearID: b.YearID, ClassID: b.ClassID, Name: b.Name, Capacity: b.Capacity})
			return &httpapi.One[Named]{Body: Named{id, b.Name}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/sections/{id}", Permission: "classes:manage", Summary: "Change a section's name or seats", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body SectionInput
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			// The update locks the row, so nobody can join while the seats are counted.
			if _, err := changed(q.UpdateSection(ctx, sqlc.UpdateSectionParams{ID: in.ID, Name: in.Body.Name, Capacity: in.Body.Capacity})); err != nil {
				return nil, err
			}
			n, err := q.CountSeats(ctx, in.ID)
			if err == nil && n > int64(in.Body.Capacity) {
				err = huma.Error409Conflict("More students than that are already in this section. Move some first.")
			}
			return nil, err
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/sections/{id}", Permission: "classes:manage", Summary: "Remove an empty section", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return changed(sqlc.New(req.Tx).DeleteSection(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/sections/{id}/teachers", Permission: "classes:manage", Summary: "Set who teaches a subject, or the class teacher", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				SubjectID  *uuid.UUID `json:"subjectId,omitempty" doc:"Leave out for the class teacher"`
				EmployeeID uuid.UUID  `json:"employeeId"`
			}
		}) (*httpapi.None, error) {
			return nil, sqlc.New(req.Tx).SaveAssignment(ctx, sqlc.SaveAssignmentParams{SchoolID: req.School, SectionID: in.ID, SubjectID: in.Body.SubjectID, EmployeeID: in.Body.EmployeeID})
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/sections/{id}/teachers/{assignment}", Permission: "classes:manage", Summary: "Remove a teacher from a section", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Assignment uuid.UUID `path:"assignment"`
		}) (*httpapi.None, error) {
			return changed(sqlc.New(req.Tx).DeleteAssignment(ctx, sqlc.DeleteAssignmentParams{ID: in.Assignment, SectionID: in.ID}))
		})
}
