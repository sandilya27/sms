// Package leave holds leave requests for students and staff.
package leave

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

type LeaveRequest struct {
	ID         uuid.UUID  `json:"id"`
	StudentID  *uuid.UUID `json:"studentId,omitempty"`
	EmployeeID *uuid.UUID `json:"employeeId,omitempty"`
	Person     string     `json:"person"`
	Kind       string     `json:"kind"`
	FromDate   string     `json:"fromDate"`
	ToDate     string     `json:"toDate"`
	Reason     string     `json:"reason"`
	Status     string     `json:"status" enum:"pending,approved,rejected,cancelled"`
	Note       string     `json:"note"`
	DecidedBy  string     `json:"decidedBy"`
	CreatedAt  time.Time  `json:"createdAt"`
	CanDecide  bool       `json:"canDecide"`
	CanCancel  bool       `json:"canCancel"`
}
type LeavePage struct {
	Total int64          `json:"total"`
	Leave []LeaveRequest `json:"leave" nullable:"false"`
}

const longest = 365 // days

func list(ctx context.Context, req *httpapi.Request, p sqlc.ListLeaveParams) (LeavePage, error) {
	p.Scope, p.DecideScope = int32(req.Person.Scope("leave:read")), int32(req.Person.Scope("leave:decide"))
	rows, err := sqlc.New(req.Tx).ListLeave(ctx, p)
	out := LeavePage{Leave: []LeaveRequest{}}
	for _, l := range rows {
		out.Total = l.Total
		out.Leave = append(out.Leave, LeaveRequest{l.ID, l.StudentID, l.EmployeeID, l.Person, l.Kind, l.FromDate, l.ToDate, l.Reason, l.Status, l.Note, l.DecidedBy, l.CreatedAt, l.CanDecide, l.CanCancel})
	}
	return out, err
}

func Routes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/leave", Permission: "leave:read", Summary: "Leave requests the caller may see, newest first"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Waiting bool  `query:"waiting" doc:"Only requests waiting for the caller's decision"`
			Page    int32 `query:"page" minimum:"1" maximum:"10000" default:"1"`
		}) (*httpapi.One[LeavePage], error) {
			p, err := list(ctx, req, sqlc.ListLeaveParams{Waiting: in.Waiting, Skip: (in.Page - 1) * 50})
			return &httpapi.One[LeavePage]{Body: p}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/leave", Permission: "leave:request", Summary: "Ask for leave", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				StudentID  *uuid.UUID `json:"studentId,omitempty"`
				EmployeeID *uuid.UUID `json:"employeeId,omitempty" doc:"Leave out both for the caller's own leave"`
				Kind       string     `json:"kind" enum:"sick,casual,earned,family,other"`
				FromDate   string     `json:"fromDate" format:"date"`
				ToDate     string     `json:"toDate" format:"date"`
				Reason     string     `json:"reason" minLength:"1" maxLength:"500" pattern:"\\S"`
			}
		}) (*httpapi.One[people.Created], error) {
			q, b := sqlc.New(req.Tx), in.Body
			from, _ := time.Parse(time.DateOnly, b.FromDate)
			to, _ := time.Parse(time.DateOnly, b.ToDate)
			switch days := int(to.Sub(from).Hours() / 24); {
			case days < 0:
				return nil, httpapi.Invalid(map[string]string{"toDate": "can't be before the first day"})
			case days >= longest:
				return nil, httpapi.Invalid(map[string]string{"toDate": "must be within a year of the first day"})
			case time.Since(from).Abs() > 400*24*time.Hour:
				return nil, httpapi.Invalid(map[string]string{"fromDate": "is too far from today"})
			}
			switch {
			case b.StudentID != nil && b.EmployeeID != nil:
				return nil, huma.Error422UnprocessableEntity("Choose a student or a staff member, not both.")
			case b.StudentID != nil:
				ok, err := q.CanSeeStudent(ctx, sqlc.CanSeeStudentParams{ID: *b.StudentID, Scope: int32(req.Scope)})
				if err != nil {
					return nil, err
				}
				if !ok {
					return nil, pgx.ErrNoRows
				}
			default:
				me, err := q.MyEmployeeID(ctx)
				if err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return nil, err
				}
				if b.EmployeeID == nil {
					if err != nil {
						return nil, huma.Error422UnprocessableEntity("You have no staff record here. To record leave for someone else, open their page.")
					}
					b.EmployeeID = &me
				} else if *b.EmployeeID != me && req.Scope < access.School {
					return nil, pgx.ErrNoRows
				}
			}
			id, err := q.RequestLeave(ctx, sqlc.RequestLeaveParams{SchoolID: req.School, StudentID: b.StudentID, EmployeeID: b.EmployeeID,
				Kind: b.Kind, FromDate: b.FromDate, ToDate: b.ToDate, Reason: strings.TrimSpace(b.Reason)})
			if err != nil {
				return nil, err
			}
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, q.NotifyLeaveRequested(ctx, id)
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/leave/{id}/decision", Permission: "leave:decide", Summary: "Approve or turn down leave. Nobody can decide their own or their child's", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Status string `json:"status" enum:"approved,rejected"`
				Note   string `json:"note,omitempty" maxLength:"300"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := httpapi.Changed(q.DecideLeave(ctx, sqlc.DecideLeaveParams{ID: in.ID, Status: in.Body.Status, Note: strings.TrimSpace(in.Body.Note), DecideScope: int32(req.Scope)})); err != nil {
				return nil, err
			}
			if err := q.WithdrawNotifications(ctx, "leave:"+in.ID.String()); err != nil {
				return nil, err
			}
			return nil, q.NotifyLeaveDecided(ctx, in.ID)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/leave/{id}/cancel", Permission: "leave:request", Summary: "Cancel leave that is waiting, or approved and not started", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			found, err := list(ctx, req, sqlc.ListLeaveParams{ID: &in.ID})
			if err != nil {
				return nil, err
			}
			if len(found.Leave) == 0 {
				return nil, pgx.ErrNoRows
			}
			if !found.Leave[0].CanCancel {
				return nil, huma.Error409Conflict("This leave can't be cancelled now. Ask the school office.")
			}
			q := sqlc.New(req.Tx)
			if err := q.CancelLeave(ctx, in.ID); err != nil {
				return nil, err
			}
			return nil, q.WithdrawNotifications(ctx, "leave:"+in.ID.String())
		})
}
