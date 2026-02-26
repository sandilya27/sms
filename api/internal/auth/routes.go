package auth

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type empty struct{}

type cookieOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

type MySchool struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Colours string    `json:"colours"`
	Roles   []string  `json:"roles" nullable:"false"`
}

type Me struct {
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	SuperAdmin     bool       `json:"superAdmin"`
	Schools        []MySchool `json:"schools" nullable:"false"`
	ActiveSchoolID *uuid.UUID `json:"activeSchoolId,omitempty"`
	Permissions    []string   `json:"permissions" nullable:"false"`
	// The person must choose their own password before anything else works.
	MustChangePassword bool `json:"mustChangePassword"`
}

func Routes(r httpapi.Router, cfg config.Config, s Service) {
	cookie := func(token string, maxAge int) *cookieOutput {
		return &cookieOutput{http.Cookie{
			Name: httpapi.SessionCookie, Value: token, Path: "/", MaxAge: maxAge,
			HttpOnly: true, Secure: cfg.Production, SameSite: http.SameSiteLaxMode,
		}}
	}

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/auth/login", Permission: httpapi.Public, Summary: "Sign in", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Email    string `json:"email" format:"email" maxLength:"254"`
				Password string `json:"password" minLength:"1" maxLength:"128"`
			}
		}) (*cookieOutput, error) {
			token, err := s.login(ctx, req, in.Body.Email, in.Body.Password)
			if err != nil {
				return nil, err
			}
			return cookie(token, int(sessionLength.Seconds())), nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/auth/student-login", Permission: httpapi.Public, Summary: "Sign in as a student without an email address", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				SchoolCode  string `json:"schoolCode" minLength:"1" maxLength:"30"`
				AdmissionNo string `json:"admissionNo" minLength:"1" maxLength:"40"`
				Password    string `json:"password" minLength:"1" maxLength:"128"`
			}
		}) (*cookieOutput, error) {
			token, err := s.studentLogin(ctx, req, in.Body.SchoolCode, in.Body.AdmissionNo, in.Body.Password)
			if err != nil {
				return nil, err
			}
			return cookie(token, int(sessionLength.Seconds())), nil
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/auth/my-password", Permission: httpapi.SignedIn, Summary: "Change your own password. Other devices are signed out", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Current  string `json:"current" minLength:"1" maxLength:"128"`
				Password string `json:"password" minLength:"10" maxLength:"128"`
			}
		}) (*empty, error) {
			return nil, s.changePassword(ctx, req, in.Body.Current, in.Body.Password)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/auth/logout", Permission: httpapi.Public, Summary: "Sign out", Status: 204},
		func(ctx context.Context, req *httpapi.Request, _ *empty) (*cookieOutput, error) {
			return cookie("", -1), sqlc.New(s.Pool).DeleteSession(ctx, access.HashToken(req.Token))
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/auth/me", Permission: httpapi.SignedIn, Summary: "Who is signed in"},
		func(_ context.Context, req *httpapi.Request, _ *empty) (*struct{ Body Me }, error) {
			p := req.Person
			me := Me{Name: p.Name, Email: p.Email, SuperAdmin: p.SuperAdmin, Schools: []MySchool{}, Permissions: p.Permissions(), MustChangePassword: p.MustChangePassword}
			for _, m := range p.Schools {
				me.Schools = append(me.Schools, MySchool{ID: m.SchoolID, Name: m.Name, Colours: m.Colours, Roles: m.Roles})
			}
			if p.Active != nil {
				me.ActiveSchoolID = &p.Active.SchoolID
			}
			return &struct{ Body Me }{me}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/auth/school", Permission: httpapi.SignedIn, Summary: "Choose the school to work in", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				SchoolID uuid.UUID `json:"schoolId"`
			}
		}) (*empty, error) {
			for _, m := range req.Person.Schools {
				if m.SchoolID == in.Body.SchoolID {
					return nil, sqlc.New(s.Pool).SetActiveSchool(ctx, sqlc.SetActiveSchoolParams{
						TokenHash: access.HashToken(req.Token), ActiveSchoolID: &m.SchoolID,
					})
				}
			}
			return nil, huma.Error404NotFound("School not found.")
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/auth/reset-requests", Permission: httpapi.Public, Summary: "Email a password reset link", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Email string `json:"email" format:"email" maxLength:"254"`
			}
		}) (*empty, error) {
			return nil, s.requestReset(ctx, req, in.Body.Email)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/auth/password", Permission: httpapi.Public, Summary: "Set a new password from a reset link", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Token    string `json:"token" minLength:"1" maxLength:"100"`
				Password string `json:"password" minLength:"10" maxLength:"128"`
			}
		}) (*empty, error) {
			return nil, s.resetPassword(ctx, req, in.Body.Token, in.Body.Password)
		})
}
