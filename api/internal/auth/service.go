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

func normalise(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// allow counts the attempt before anything is checked, so parallel guesses can't slip past.
func (s Service) allow(ctx context.Context, key string, limit int32) (bool, error) {
	n, err := sqlc.New(s.Pool).CountAttempt(ctx, sqlc.CountAttemptParams{Key: key, WindowSeconds: attemptWindow})
	return n <= limit, err
}

func (s Service) login(ctx context.Context, req *httpapi.Request, email, password string) (token string, err error) {
	email = normalise(email)
	ipKey, emailKey := "login-ip:"+req.IP, "login:"+email
	for key, limit := range map[string]int32{ipKey: maxPerIP, emailKey: maxPerEmail} {
		ok, err := s.allow(ctx, key, limit)
		if err != nil {
			return "", err
		}
		if !ok {
			httpapi.Audit(ctx, s.Pool, req, "login.blocked", map[string]string{"email": email, "ip": req.IP})
			return "", errTooMany
		}
	}

	q := sqlc.New(s.Pool)
	user, err := q.GetUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	hash := dummyHash
	if user.PasswordHash != nil {
		hash = *user.PasswordHash
	}
	match, err := verifyPassword(password, hash)
	if err != nil {
		return "", err
	}
	if !match || user.PasswordHash == nil || user.Status != "active" {
		httpapi.Audit(ctx, s.Pool, req, "login.failed", map[string]string{"email": email, "ip": req.IP})
		return "", huma.Error401Unauthorized("Email or password is incorrect.")
	}

	token = newToken()
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := db.SetActor(ctx, tx, db.Actor{UserID: user.ID, RequestID: req.RequestID, Action: "login"}); err != nil {
			return err
		}
		schools, err := access.Schools(ctx, q, user.ID)
		if err != nil {
			return err
		}
		var active *uuid.UUID
		if len(schools) == 1 {
			active = &schools[0].SchoolID
		}
		if err := q.ClearAttempts(ctx, emailKey); err != nil {
			return err
		}
		if err := q.ForgiveAttempt(ctx, ipKey); err != nil {
			return err
		}
		if err := audit(ctx, q, req, "login.succeeded", user.ID, active); err != nil {
			return err
		}
		return q.CreateSession(ctx, sqlc.CreateSessionParams{
			TokenHash: access.HashToken(token), UserID: user.ID, ActiveSchoolID: active,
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
	email = normalise(email)
	for key, limit := range map[string]int32{"reset-ip:" + req.IP: maxPerIP, "reset:" + email: 3} {
		if ok, err := s.allow(ctx, key, limit); err != nil {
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
	if ok, err := s.allow(ctx, "reset-use-ip:"+req.IP, maxPerIP); err != nil {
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

// NewResetLink creates a single-use link. Only the token's hash is stored.
func NewResetLink(ctx context.Context, q *sqlc.Queries, webOrigin string, user uuid.UUID) (string, error) {
	token := newToken()
	err := q.CreateResetToken(ctx, sqlc.CreateResetTokenParams{
		TokenHash: access.HashToken(token), UserID: user, ExpiresAt: time.Now().Add(resetLength),
	})
	// After # so the token stays out of server logs and Referer headers.
	return webOrigin + "/reset-password#" + url.QueryEscape(token), err
}
