// Package jobs runs background work. Any job can run twice, so each must be safe to repeat.
package jobs

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/mail"
)

type Client = river.Client[pgx.Tx]

// PasswordReset carries only the user. The worker makes the token, so it is never stored in the queue.
type PasswordReset struct {
	UserID uuid.UUID `json:"user_id"`
}

func (PasswordReset) Kind() string { return "password_reset" }

type passwordResetWorker struct {
	river.WorkerDefaults[PasswordReset]
	pool *pgxpool.Pool
	cfg  config.Config
}

func (w *passwordResetWorker) Work(ctx context.Context, job *river.Job[PasswordReset]) error {
	q := sqlc.New(w.pool)
	user, err := q.GetUser(ctx, job.Args.UserID)
	if err != nil {
		return err
	}
	link, err := auth.NewResetLink(ctx, q, w.cfg.WebOrigin, user.ID)
	if err != nil {
		return err
	}
	return mail.Send(ctx, w.cfg, user.Email, "Reset your password",
		"Hello "+user.Name+",\n\nUse this link to choose a new password. It works once and expires in 30 minutes.\n\n"+link+
			"\n\nIf you didn't ask for this, ignore this email. Your password has not changed.")
}

// Cleanup removes expired sessions, tokens and login counters.
type Cleanup struct{}

func (Cleanup) Kind() string { return "cleanup" }

type cleanupWorker struct {
	river.WorkerDefaults[Cleanup]
	pool *pgxpool.Pool
}

func (w *cleanupWorker) Work(ctx context.Context, _ *river.Job[Cleanup]) error {
	q := sqlc.New(w.pool)
	for _, remove := range []func(context.Context) (int64, error){q.DeleteExpiredSessions, q.DeleteExpiredTokens, q.DeleteExpiredThrottle} {
		if _, err := remove(ctx); err != nil {
			return err
		}
	}
	return nil
}

// NewQueue can add jobs but never runs them. The API uses it.
func NewQueue(pool *pgxpool.Pool) (*Client, error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{})
}

func NewWorker(pool *pgxpool.Pool, cfg config.Config) (*Client, error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &passwordResetWorker{pool: pool, cfg: cfg})
	river.AddWorker(workers, &cleanupWorker{pool: pool})
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		// Rebuilding indexes needs table ownership, which this role doesn't have.
		ReindexerSchedule: river.NeverSchedule(),
		PeriodicJobs: []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour),
			func() (river.JobArgs, *river.InsertOpts) { return Cleanup{}, nil }, &river.PeriodicJobOpts{RunOnStart: true})},
	})
}
