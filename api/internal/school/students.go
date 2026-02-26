package school

import (
	"context"
	"crypto/rand"

	"github.com/danielgtaylor/huma/v2"

	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

// StudentLogin is shown once, for the school to print or pass on.
type StudentLogin struct {
	Name        string `json:"name"`
	SchoolCode  string `json:"schoolCode"`
	AdmissionNo string `json:"admissionNo"`
	Password    string `json:"password" doc:"Works once: the student must choose a new one"`
}

// firstPassword has 60 random bits and no characters that look alike, such as O and 0.
func firstPassword() string {
	t := rand.Text()
	return t[:4] + "-" + t[4:8] + "-" + t[8:12]
}

func studentRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/students/{id}/login", Permission: "students:manage", Summary: "Give a student a sign-in, or a new password if they have one"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[StudentLogin], error) {
			q := sqlc.New(req.Tx)
			s, err := q.GetStudent(ctx, sqlc.GetStudentParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			school, err := q.GetSchool(ctx, req.School)
			if err != nil {
				return nil, err
			}
			password := firstPassword()
			ok, err := q.SetStudentPassword(ctx, sqlc.SetStudentPasswordParams{StudentID: in.ID, PasswordHash: auth.HashPassword(password)})
			if err == nil && !ok {
				err = huma.Error409Conflict("This student has left, or signs in with an email address and can reset their own password.")
			}
			return &httpapi.One[StudentLogin]{Body: StudentLogin{s.Name, school.Code, s.AdmissionNo, password}}, err
		})

	// shortcut: passwords are hashed one after another, about 2 seconds for 60 students; hash in parallel if schools have far larger sections.
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/sections/{id}/student-logins", Permission: "students:manage", Summary: "Give a sign-in to every student in a section who has none"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.List[StudentLogin], error) {
			q := sqlc.New(req.Tx)
			school, err := q.GetSchool(ctx, req.School)
			if err != nil {
				return nil, err
			}
			rows, err := q.ListStudentsWithoutAccount(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := []StudentLogin{}
			for _, s := range rows {
				password := firstPassword()
				if ok, err := q.SetStudentPassword(ctx, sqlc.SetStudentPasswordParams{StudentID: s.ID, PasswordHash: auth.HashPassword(password)}); err != nil {
					return nil, err
				} else if ok {
					out = append(out, StudentLogin{s.Name, school.Code, s.AdmissionNo, password})
				}
			}
			return &httpapi.List[StudentLogin]{Body: out}, nil
		})
}
