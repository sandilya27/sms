// Package platform is the Super Admin console, and the public form schools apply with.
package platform

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/jobs"
	"github.com/sandilya27/sms/api/internal/people"
)

type PlatformSchool struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Code    string    `json:"code"`
	Colours string    `json:"colours"`
	Logo    string    `json:"logo"`
	Status  string    `json:"status" enum:"active,suspended"`
	City    string    `json:"city"`
	People  int64     `json:"people"`
	// Who has been asked to take the school over from its admins.
	Takeover string `json:"takeover" doc:"Email of someone invited to replace the school's admins"`
}

type Application struct {
	ID          uuid.UUID `json:"id"`
	SchoolName  string    `json:"schoolName"`
	City        string    `json:"city"`
	State       string    `json:"state"`
	ContactName string    `json:"contactName"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	Status      string    `json:"status" enum:"pending,approved,rejected"`
	Reason      string    `json:"reason"`
	CreatedAt   time.Time `json:"createdAt"`
}

func Routes(r httpapi.Router, queue *jobs.Client) {
	limits := auth.Service{Pool: r.Pool}

	invite := func(ctx context.Context, tx pgx.Tx, school uuid.UUID, email string) error {
		id, err := sqlc.New(tx).InviteFirstAdmin(ctx, sqlc.InviteFirstAdminParams{SchoolID: school, Email: email})
		if err == nil {
			_, err = queue.InsertTx(ctx, tx, jobs.Invitation{SchoolID: school, InvitationID: id}, nil)
		}
		return err
	}

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/school-applications", Permission: httpapi.Public, Summary: "Apply for a school account", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				SchoolName  string `json:"schoolName" minLength:"1" maxLength:"120" pattern:"\\S"`
				City        string `json:"city" minLength:"1" maxLength:"80" pattern:"\\S"`
				State       string `json:"state" minLength:"1" maxLength:"80" pattern:"\\S"`
				ContactName string `json:"contactName" minLength:"1" maxLength:"120" pattern:"\\S"`
				Email       string `json:"email" format:"email" maxLength:"254"`
				Phone       string `json:"phone" maxLength:"20"`
			}
		}) (*httpapi.None, error) {
			b := in.Body
			phone, ok := people.Phone(b.Phone)
			if !ok {
				return nil, httpapi.Invalid(map[string]string{"phone": "must be a 10-digit Indian mobile number"})
			}
			if ok, err := limits.Allow(ctx, "apply-ip:"+req.IP, 10); err != nil {
				return nil, err
			} else if !ok {
				return nil, huma.Error429TooManyRequests("Too many applications from here. Wait 15 minutes and try again.")
			}
			return nil, pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
				if err := db.SetActor(ctx, tx, db.Actor{RequestID: req.RequestID, Action: "school.applied"}); err != nil {
					return err
				}
				return sqlc.New(tx).Apply(ctx, sqlc.ApplyParams{SchoolName: b.SchoolName, City: b.City, State: b.State, ContactName: b.ContactName,
					Email: auth.Normalise(b.Email), Phone: phone})
			})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/platform/applications", Permission: "platform_schools:read", Summary: "School applications, waiting ones first"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[Application], error) {
			rows, err := sqlc.New(req.Tx).ListApplications(ctx)
			out := []Application{}
			for _, a := range rows {
				out = append(out, Application(a))
			}
			return &httpapi.List[Application]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/platform/applications/{id}/approve", Permission: "platform_schools:manage", Summary: "Open the school and invite its first admin", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Code string `json:"code" pattern:"^[a-z0-9-]{2,30}$" patternDescription:"2 to 30 small letters, numbers or hyphens"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			a, err := q.LockApplication(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			school, err := q.CreateSchool(ctx, sqlc.CreateSchoolParams{Name: a.SchoolName, Code: in.Body.Code, Email: a.Email, Phone: a.Phone, City: a.City, State: a.State})
			if err != nil {
				return nil, err
			}
			if err := q.DecideApplication(ctx, sqlc.DecideApplicationParams{ID: in.ID, Status: "approved", OpenedSchool: &school}); err != nil {
				return nil, err
			}
			return nil, invite(ctx, req.Tx, school, a.Email)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/platform/applications/{id}/reject", Permission: "platform_schools:manage", Summary: "Turn an application down", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"\\S"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := q.LockApplication(ctx, in.ID); err != nil {
				return nil, err
			}
			return nil, q.DecideApplication(ctx, sqlc.DecideApplicationParams{ID: in.ID, Status: "rejected", Reason: in.Body.Reason})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/platform/schools", Permission: "platform_schools:read", Summary: "List every school"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[PlatformSchool], error) {
			rows, err := sqlc.New(req.Tx).ListSchools(ctx)
			out := []PlatformSchool{}
			for _, s := range rows {
				out = append(out, PlatformSchool(s))
			}
			return &httpapi.List[PlatformSchool]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/platform/schools/{id}/status", Permission: "platform_schools:manage", Summary: "Suspend or reopen a school. Suspending ends everyone's access at once", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Status string `json:"status" enum:"active,suspended"`
			}
		}) (*httpapi.None, error) {
			n, err := sqlc.New(req.Tx).SetSchoolStatus(ctx, sqlc.SetSchoolStatusParams{ID: in.ID, Status: in.Body.Status})
			if err == nil && n == 0 {
				err = pgx.ErrNoRows
			}
			return nil, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/platform/schools/{id}/admin-invitation", Permission: "platform_schools:manage", Summary: "Invite an admin, for when the first invitation was lost", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Email string `json:"email" format:"email" maxLength:"254"`
			}
		}) (*httpapi.None, error) {
			return nil, invite(ctx, req.Tx, in.ID, auth.Normalise(in.Body.Email))
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/platform/schools/{id}/takeover", Permission: "platform_schools:manage", Summary: "Invite someone to replace all of a school's admins, for when they have gone or are in dispute. Nothing changes until it is accepted", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Email  string `json:"email" format:"email" maxLength:"254"`
				Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"\\S" doc:"Kept in the audit log"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := q.CancelTakeovers(ctx, in.ID); err != nil { // one at a time
				return nil, err
			}
			id, err := q.TakeOver(ctx, sqlc.TakeOverParams{SchoolID: in.ID, Email: auth.Normalise(in.Body.Email), Takeover: in.Body.Reason})
			if err == nil {
				_, err = queue.InsertTx(ctx, req.Tx, jobs.Invitation{SchoolID: in.ID, InvitationID: id}, nil)
			}
			return nil, err
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/platform/schools/{id}/takeover", Permission: "platform_schools:manage", Summary: "Withdraw it, if it hasn't been accepted", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).CancelTakeovers(ctx, in.ID))
		})
}
