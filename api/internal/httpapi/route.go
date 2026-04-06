// Package httpapi holds the one way to declare a route.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
)

// Permissions that are not in the role map.
const (
	Public   = "public"    // anyone, signed in or not
	SignedIn = "signed-in" // any account, with or without a school
)

type Op struct {
	Method     string
	Path       string
	Permission string // Public, SignedIn, or a name from the access package
	Summary    string
	Status     int // success status; default 200, or 204 with no body
}

type Router struct {
	API  huma.API
	Pool *pgxpool.Pool
}

// Request is what a handler knows about the caller.
type Request struct {
	Meta
	// Tx is limited to the active school, or to platform reads. It commits when the
	// handler succeeds. It is nil for Public and SignedIn routes, which must save some
	// things even when they fail, such as login attempts.
	Tx     pgx.Tx
	Person *access.Person // nil for Public
	Scope  access.Scope   // how much of the school the caller may touch
	School uuid.UUID
	// AfterCommit, if the handler sets it, runs once its changes are saved. Calls to
	// other companies go here, so they never hold a transaction open.
	AfterCommit func(context.Context) error
}

// Route registers a handler behind its permission. Forgetting the permission, or
// misspelling it, stops the API from starting.
func Route[I, O any](r Router, op Op, handle func(context.Context, *Request, *I) (*O, error)) {
	school, platform := access.IsSchoolPermission(op.Permission), access.IsPlatformPermission(op.Permission)
	if !school && !platform && op.Permission != Public && op.Permission != SignedIn {
		panic("route " + op.Method + " " + op.Path + " has no valid permission: " + op.Permission)
	}

	spec := huma.Operation{Method: op.Method, Path: "/api/v1" + op.Path, Summary: op.Summary, DefaultStatus: op.Status}
	spec.OperationID = huma.GenerateOperationID(op.Method, op.Path, (*O)(nil))

	huma.Register(r.API, spec, func(ctx context.Context, in *I) (*O, error) {
		meta := MetaFrom(ctx)
		req := &Request{Meta: meta}
		if op.Permission == Public {
			out, err := handle(ctx, req, in)
			return out, clean(meta, err)
		}

		var out *O
		var denied bool
		err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) (err error) {
			actor := db.Actor{RequestID: meta.RequestID, Action: op.Permission}
			if req.Person, err = access.Load(ctx, tx, meta.Token, actor); err != nil {
				return err
			}
			if req.Person.MustChangePassword && op.Permission != SignedIn {
				return huma.Error403Forbidden("Choose your own password first.")
			}
			switch {
			case op.Permission == SignedIn:
				return nil
			case platform:
				if denied = !req.Person.SuperAdmin; denied {
					return errDenied
				}
				if err = db.EnterPlatform(ctx, tx); err != nil {
					return err
				}
			default:
				if req.Person.Active == nil {
					return huma.Error403Forbidden("Choose a school first.")
				}
				req.School = req.Person.Active.SchoolID
				req.Scope = req.Person.Scope(op.Permission)
				if denied = req.Scope == access.None; denied {
					return errDenied
				}
				if err = db.EnterSchool(ctx, tx, req.School); err != nil {
					return err
				}
			}
			req.Tx = tx
			out, err = handle(ctx, req, in)
			return err
		})
		if denied {
			// Outside the transaction, which has rolled back.
			Audit(ctx, r.Pool, req, "permission.denied", map[string]string{"permission": op.Permission})
		}
		if err == nil && op.Permission == SignedIn {
			out, err = handle(ctx, req, in)
		}
		if err == nil && req.AfterCommit != nil {
			err = req.AfterCommit(ctx)
		}
		return out, clean(meta, err)
	})
}

var errDenied = huma.Error403Forbidden("You don't have permission to do this.")

// What to say when the database refuses something that needs more than "already exists".
var conflicts = map[string]string{
	"periods_overlap":              "Those times overlap another period.",
	"slots_teacher_free":           "That teacher already has a lesson at that time in another section.",
	"cover_teacher_free":           "That teacher is already covering another lesson then.",
	"leave_student_overlap":        "There is already leave on some of these dates.",
	"leave_employee_overlap":       "There is already leave on some of these dates.",
	"admission_applications_once":  "There is already an open application for this child, with this mobile number.",
	"payroll_runs_month":           "That month has already been started.",
	"loans_copy_out":               "That copy is already lent. Take it back first.",
	"loans_school_id_copy_id_fkey": "This book has been lent before, so its record stays. Mark its copies as withdrawn instead.",
	"marks_paper":                  "Marks have already been entered for this. Clear them first.",
}

// clean keeps internal details out of responses.
func clean(meta Meta, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, access.ErrSignedOut) {
		return huma.Error401Unauthorized("Sign in to continue.")
	}
	if known := huma.StatusError(nil); errors.As(err, &known) {
		return known
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return huma.Error404NotFound("Not found. It may have been removed, or you may not have access to it.")
	}
	if pg := (*pgconn.PgError)(nil); errors.As(err, &pg) {
		if message, ok := conflicts[pg.ConstraintName]; ok {
			return huma.Error409Conflict(message)
		}
		switch pg.Code {
		case "23505":
			return huma.Error409Conflict("That already exists.")
		case "23503":
			return huma.Error409Conflict("This is still in use, or something it needs has been removed.")
		}
	}
	if !errors.Is(err, context.Canceled) {
		slog.Error("request failed", "request_id", meta.RequestID, "error", err)
	}
	return huma.NewError(http.StatusInternalServerError, "Something went wrong. Quote reference "+meta.RequestID+" to support.")
}

// Audit records an event that changes no row. It logs rather than fails, so a denied
// request stays denied.
func Audit(ctx context.Context, q sqlc.DBTX, req *Request, action string, detail map[string]string) {
	p := sqlc.AuditEventParams{Action: action, RequestID: req.RequestID}
	if req.Person != nil {
		p.UserID = &req.Person.UserID
		if req.Person.Active != nil {
			p.SchoolID = &req.Person.Active.SchoolID
		}
	}
	p.Detail, _ = json.Marshal(detail)
	if err := sqlc.New(q).AuditEvent(ctx, p); err != nil {
		slog.Error("audit event not saved", "action", action, "request_id", req.RequestID, "error", err)
	}
}
