// Package auth signs people in and out and resets passwords.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

const (
	sessionLength = 7 * 24 * time.Hour
	resetLength   = 30 * time.Minute

	attemptWindow = 15 * 60 // seconds
	maxPerEmail   = 5
	maxPerIP      = 100 // failures only: a whole school can share one address
)

type Service struct {
	Pool *pgxpool.Pool
	// QueueReset asks the worker to email a reset link.
	QueueReset func(ctx context.Context, user uuid.UUID) error
}

var errTooMany = huma.Error429TooManyRequests("Too many attempts. Wait 15 minutes, or reset your password.")

func Normalise(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Allow counts the attempt before anything is checked, so parallel guesses can't slip past.
func (s Service) Allow(ctx context.Context, key string, limit int32) (bool, error) {
	n, err := sqlc.New(s.Pool).CountAttempt(ctx, sqlc.CountAttemptParams{Key: key, WindowSeconds: attemptWindow})
	return n <= limit, err
}

// account is what signing in needs to know. A missing account has a zero ID.
type account struct {
	id     uuid.UUID
	hash   *string
	active bool
}

func (s Service) login(ctx context.Context, req *httpapi.Request, email, password string) (string, error) {
	email = Normalise(email)
	return s.signIn(ctx, req, email, password, "Email or password is incorrect.", func(q *sqlc.Queries) (account, error) {
		u, err := q.GetUserByEmail(ctx, email)
		return account{u.ID, u.PasswordHash, u.Status == "active"}, err
	})
}

// studentLogin is for students who have no email address.
func (s Service) studentLogin(ctx context.Context, req *httpapi.Request, code, admissionNo, password string) (string, error) {
	code, admissionNo = Normalise(code), strings.Join(strings.Fields(strings.ToLower(admissionNo)), " ")
	return s.signIn(ctx, req, code+"/"+admissionNo, password, "School code, admission number or password is incorrect.", func(q *sqlc.Queries) (account, error) {
		u, err := q.FindStudentLogin(ctx, sqlc.FindStudentLoginParams{Code: code, AdmissionNo: admissionNo})
		return account{u.ID, u.PasswordHash, u.Status == "active"}, err
	})
}

// signIn takes who as typed, to count attempts and for the audit log.
func (s Service) signIn(ctx context.Context, req *httpapi.Request, who, password, wrong string, find func(*sqlc.Queries) (account, error)) (token string, err error) {
	ipKey, whoKey := "login-ip:"+req.IP, "login:"+who
	for key, limit := range map[string]int32{ipKey: maxPerIP, whoKey: maxPerEmail} {
		ok, err := s.Allow(ctx, key, limit)
		if err != nil {
			return "", err
		}
		if !ok {
			httpapi.Audit(ctx, s.Pool, req, "login.blocked", map[string]string{"who": who, "ip": req.IP})
			return "", errTooMany
		}
	}

	q := sqlc.New(s.Pool)
	user, err := find(q)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	hash := dummyHash
	if user.hash != nil {
		hash = *user.hash
	}
	match, err := verifyPassword(password, hash)
	if err != nil {
		return "", err
	}
	if !match || user.hash == nil || !user.active {
		httpapi.Audit(ctx, s.Pool, req, "login.failed", map[string]string{"who": who, "ip": req.IP})
		return "", huma.Error401Unauthorized(wrong)
	}

	token = NewToken()
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := db.SetActor(ctx, tx, db.Actor{UserID: user.id, RequestID: req.RequestID, Action: "login"}); err != nil {
			return err
		}
		schools, err := access.Schools(ctx, q, user.id)
		if err != nil {
			return err
		}
		var active *uuid.UUID
		if len(schools) == 1 {
			active = &schools[0].SchoolID
		}
		if err := q.ClearAttempts(ctx, whoKey); err != nil {
			return err
		}
		if err := q.ForgiveAttempt(ctx, ipKey); err != nil {
			return err
		}
		if err := audit(ctx, q, req, "login.succeeded", user.id, active); err != nil {
			return err
		}
		return q.CreateSession(ctx, sqlc.CreateSessionParams{
			TokenHash: access.HashToken(token), UserID: user.id, ActiveSchoolID: active,
			Ip: req.IP, UserAgent: req.UserAgent, ExpiresAt: time.Now().Add(sessionLength),
		})
	})
	return token, err
}

func audit(ctx context.Context, q *sqlc.Queries, req *httpapi.Request, action string, user uuid.UUID, school *uuid.UUID) error {
	detail, _ := json.Marshal(map[string]string{"ip": req.IP})
	return q.AuditEvent(ctx, sqlc.AuditEventParams{Action: action, UserID: &user, SchoolID: school, RequestID: req.RequestID, Detail: detail})
}

// requestReset never reveals whether the account exists.
func (s Service) requestReset(ctx context.Context, req *httpapi.Request, email string) error {
	email = Normalise(email)
	for key, limit := range map[string]int32{"reset-ip:" + req.IP: maxPerIP, "reset:" + email: 3} {
		if ok, err := s.Allow(ctx, key, limit); err != nil {
			return err
		} else if !ok {
			return huma.Error429TooManyRequests("Too many reset requests. Wait 15 minutes and try again.")
		}
	}
	user, err := sqlc.New(s.Pool).GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && user.Status != "active") {
		return nil
	}
	if err != nil {
		return err
	}
	return s.QueueReset(ctx, user.ID)
}

func (s Service) resetPassword(ctx context.Context, req *httpapi.Request, token, password string) error {
	if ok, err := s.Allow(ctx, "reset-use-ip:"+req.IP, maxPerIP); err != nil {
		return err
	} else if !ok {
		return errTooMany
	}
	hash := HashPassword(password)
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		user, err := q.UseResetToken(ctx, access.HashToken(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return huma.Error400BadRequest("This link has expired or was already used. Request a new one.")
		}
		if err != nil {
			return err
		}
		if err := db.SetActor(ctx, tx, db.Actor{UserID: user.ID, RequestID: req.RequestID, Action: "password.reset"}); err != nil {
			return err
		}
		if err := q.SetPassword(ctx, sqlc.SetPasswordParams{ID: user.ID, PasswordHash: &hash}); err != nil {
			return err
		}
		if err := q.ExpireUserTokens(ctx, user.ID); err != nil {
			return err
		}
		if err := q.DeleteUserSessions(ctx, user.ID); err != nil {
			return err
		}
		return q.ClearAttempts(ctx, "login:"+user.Email)
	})
}

// changePassword signs the person out everywhere else.
func (s Service) changePassword(ctx context.Context, req *httpapi.Request, current, password string) error {
	key := "password:" + req.Person.UserID.String()
	if ok, err := s.Allow(ctx, key, maxPerEmail); err != nil {
		return err
	} else if !ok {
		return errTooMany
	}
	user, err := sqlc.New(s.Pool).GetUser(ctx, req.Person.UserID)
	if err != nil {
		return err
	}
	match := false
	if user.PasswordHash != nil {
		if match, err = verifyPassword(current, *user.PasswordHash); err != nil {
			return err
		}
	}
	if !match {
		return httpapi.Invalid(map[string]string{"current": "is not your current password"})
	}
	if current == password {
		return httpapi.Invalid(map[string]string{"password": "must be different from the current one"})
	}
	hash := HashPassword(password)
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := db.SetActor(ctx, tx, db.Actor{UserID: user.ID, RequestID: req.RequestID, Action: "password.change"}); err != nil {
			return err
		}
		if err := q.SetPassword(ctx, sqlc.SetPasswordParams{ID: user.ID, PasswordHash: &hash}); err != nil {
			return err
		}
		if err := q.ExpireUserTokens(ctx, user.ID); err != nil {
			return err
		}
		if err := q.DeleteOtherSessions(ctx, sqlc.DeleteOtherSessionsParams{UserID: user.ID, TokenHash: access.HashToken(req.Token)}); err != nil {
			return err
		}
		return q.ClearAttempts(ctx, key)
	})
}

// NewResetLink creates a single-use link. Only the token's hash is stored.
func NewResetLink(ctx context.Context, q *sqlc.Queries, webOrigin string, user uuid.UUID) (string, error) {
	token := NewToken()
	err := q.CreateResetToken(ctx, sqlc.CreateResetTokenParams{
		TokenHash: access.HashToken(token), UserID: user, ExpiresAt: time.Now().Add(resetLength),
	})
	// After # so the token stays out of server logs and Referer headers.
	return webOrigin + "/reset-password#" + url.QueryEscape(token), err
}
