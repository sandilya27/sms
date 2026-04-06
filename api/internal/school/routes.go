// Package school holds a school's own settings, its accounts and invitations.
package school

import (
	"context"
	"errors"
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

type Settings struct {
	Name           string `json:"name" minLength:"1" maxLength:"120" pattern:"\\S"`
	Code           string `json:"code" readOnly:"true"`
	Phone          string `json:"phone" maxLength:"30"`
	Email          string `json:"email" maxLength:"254"`
	Address        string `json:"address" maxLength:"300"`
	City           string `json:"city" maxLength:"80"`
	State          string `json:"state" maxLength:"80"`
	Pin            string `json:"pin" pattern:"^([1-9][0-9]{5})?$" patternDescription:"a 6-digit PIN code"`
	AttendanceMode string `json:"attendanceMode" enum:"day,period" doc:"Take student attendance once a day, or in every period"`
}

type Member struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
	Duties []string  `json:"duties" nullable:"false" enum:"library,transport,hostel" doc:"What they run besides their role"`
	IsMe   bool      `json:"isMe"`
}
type Invitation struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
	Expired   bool      `json:"expired"`
	HandsOver string    `json:"handsOver" doc:"The admin whose role ends when this is accepted"`
	Takeover  bool      `json:"takeover" doc:"Made by the platform. Every other admin's role ends when it is accepted"`
}
type InvitationInfo struct {
	Email      string `json:"email"`
	Role       string `json:"role"`
	School     string `json:"school"`
	Colours    string `json:"colours"`
	Logo       string `json:"logo"`
	Motto      string `json:"motto"`
	HasAccount bool   `json:"hasAccount"`
	HandsOver  string `json:"handsOver" doc:"The admin whose role ends when this is accepted"`
	Takeover   bool   `json:"takeover" doc:"Every other admin's role ends when this is accepted"`
}

var errLink = huma.Error400BadRequest("This invitation has expired, was withdrawn or was already used. Ask your school to send a new one.")

func Routes(r httpapi.Router, queue *jobs.Client) {
	studentRoutes(r)
	lookRoutes(r)
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/school", Permission: "school:read", Summary: "The school's settings"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.One[Settings], error) {
			s, err := sqlc.New(req.Tx).GetSchool(ctx, req.School)
			return &httpapi.One[Settings]{Body: Settings(s)}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/school", Permission: "school:manage", Summary: "Change the school's settings", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[Settings]) (*httpapi.None, error) {
			s := in.Body
			return nil, sqlc.New(req.Tx).UpdateSchool(ctx, sqlc.UpdateSchoolParams{ID: req.School, Name: s.Name,
				Phone: s.Phone, Email: s.Email, Address: s.Address, City: s.City, State: s.State, Pin: s.Pin, AttendanceMode: s.AttendanceMode})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/members", Permission: "roles:read", Summary: "Who can sign in to the school, one row per role"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[Member], error) {
			rows, err := sqlc.New(req.Tx).ListMembers(ctx)
			out := []Member{}
			for _, m := range rows {
				out = append(out, Member(m))
			}
			return &httpapi.List[Member]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/members/{id}/duties", Permission: "roles:manage", Summary: "Let someone on the staff run the library, transport or hostel", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Duties []string `json:"duties" nullable:"false" enum:"library,transport,hostel" uniqueItems:"true"`
			}
		}) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).SetDuties(ctx, sqlc.SetDutiesParams{ID: in.ID, Duties: in.Body.Duties}))
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/members/{id}", Permission: "roles:manage", Summary: "Take a role away. It stops working at once", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if err := q.LockSchool(ctx, req.School); err != nil { // one admin check at a time
				return nil, err
			}
			role, err := q.DeleteMembership(ctx, in.ID)
			if err != nil || role != access.SchoolAdmin {
				return nil, err
			}
			return nil, people.KeepAnAdmin(ctx, q)
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/invitations", Permission: "roles:read", Summary: "Invitations nobody has accepted yet"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[Invitation], error) {
			rows, err := sqlc.New(req.Tx).ListInvitations(ctx)
			out := []Invitation{}
			for _, i := range rows {
				out = append(out, Invitation(i))
			}
			return &httpapi.List[Invitation]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/invitations/{id}", Permission: "roles:manage", Summary: "Withdraw an invitation", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).DeleteInvitation(ctx, in.ID))
		})

	send := func(ctx context.Context, req *httpapi.Request, id uuid.UUID, err error) (*httpapi.None, error) {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, huma.Error409Conflict("Add an email address first. People who have left can't be invited.")
		}
		if err != nil {
			return nil, err
		}
		_, err = queue.InsertTx(ctx, req.Tx, jobs.Invitation{SchoolID: req.School, InvitationID: id}, nil)
		return nil, err
	}
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/employees/{id}/invitation", Permission: "roles:manage", Summary: "Email a teacher or staff member an invitation. Sending again replaces the old link", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Role string `json:"role" enum:"school_admin,principal,vice_principal,teacher,accountant,staff"`
			}
		}) (*httpapi.None, error) {
			id, err := sqlc.New(req.Tx).InviteEmployee(ctx, sqlc.InviteEmployeeParams{Role: in.Body.Role, EmployeeID: in.ID})
			return send(ctx, req, id, err)
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/guardians/{id}/invitation", Permission: "roles:manage", Summary: "Email a guardian an invitation. Sending again replaces the old link", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			id, err := sqlc.New(req.Tx).InviteGuardian(ctx, in.ID)
			return send(ctx, req, id, err)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/school/hand-over", Permission: "roles:manage", Summary: "Invite someone to take over your School Admin role. You keep it until they accept", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Email string `json:"email" format:"email" maxLength:"254"`
			}
		}) (*httpapi.None, error) {
			email := auth.Normalise(in.Body.Email)
			if email == req.Person.Email {
				return nil, httpapi.Invalid(map[string]string{"email": "is your own. Enter the new admin's"})
			}
			id, err := sqlc.New(req.Tx).HandOver(ctx, sqlc.HandOverParams{SchoolID: req.School, Email: email})
			return send(ctx, req, id, err)
		})

	// The token is in the body, not the address, so it stays out of server logs.
	find := func(ctx context.Context, token string) (i InvitationInfo, err error) {
		err = r.Pool.QueryRow(ctx, `select email, role, school, colours, logo, motto, has_account, hands_over, takeover from find_invitation($1)`, access.HashToken(token)).
			Scan(&i.Email, &i.Role, &i.School, &i.Colours, &i.Logo, &i.Motto, &i.HasAccount, &i.HandsOver, &i.Takeover)
		if errors.Is(err, pgx.ErrNoRows) {
			err = errLink
		}
		return i, err
	}
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/auth/invitation", Permission: httpapi.Public, Summary: "Look up an invitation from its link"},
		func(ctx context.Context, _ *httpapi.Request, in *struct {
			Body struct {
				Token string `json:"token" minLength:"1" maxLength:"100"`
			}
		}) (*httpapi.One[InvitationInfo], error) {
			i, err := find(ctx, in.Body.Token)
			return &httpapi.One[InvitationInfo]{Body: i}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/auth/invitation/accept", Permission: httpapi.Public, Summary: "Accept an invitation, creating an account if there isn't one", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Token    string `json:"token" minLength:"1" maxLength:"100"`
				Name     string `json:"name,omitempty" maxLength:"120" doc:"For a new account"`
				Password string `json:"password,omitempty" maxLength:"128" doc:"For a new account"`
			}
		}) (*httpapi.None, error) {
			b := in.Body
			i, err := find(ctx, b.Token)
			if err != nil {
				return nil, err
			}
			var hash *string
			if b.Name = strings.TrimSpace(b.Name); !i.HasAccount {
				wrong := map[string]string{}
				if b.Name == "" {
					wrong["name"] = "is required"
				}
				if len([]rune(b.Password)) < 10 {
					wrong["password"] = "must be at least 10 characters"
				}
				if err := httpapi.Invalid(wrong); err != nil {
					return nil, err
				}
				h := auth.HashPassword(b.Password)
				hash = &h
			}
			return nil, pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
				if err := db.SetActor(ctx, tx, db.Actor{RequestID: req.RequestID, Action: "invitation.accepted"}); err != nil {
					return err
				}
				var ok bool
				if err := tx.QueryRow(ctx, `select accept_invitation($1, $2, $3)`, access.HashToken(b.Token), b.Name, hash).Scan(&ok); err != nil {
					return err
				}
				if !ok {
					return errLink
				}
				return nil
			})
		})
}
