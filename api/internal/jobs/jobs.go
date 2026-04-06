// Package jobs runs background work. Any job can run twice, so each must be safe to repeat.
package jobs

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/fees"
	"github.com/sandilya27/sms/api/internal/mail"
	"github.com/sandilya27/sms/api/internal/people"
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

// Invitation carries no token either: the worker makes it, so a retry replaces the link.
type Invitation struct {
	SchoolID     uuid.UUID `json:"school_id"`
	InvitationID uuid.UUID `json:"invitation_id"`
}

func (Invitation) Kind() string { return "invitation" }

const invitationLength = 7 * 24 * time.Hour

type invitationWorker struct {
	river.WorkerDefaults[Invitation]
	pool *pgxpool.Pool
	cfg  config.Config
}

func (w *invitationWorker) Work(ctx context.Context, job *river.Job[Invitation]) error {
	token, expires := auth.NewToken(), time.Now().Add(invitationLength)
	var i sqlc.SetInvitationTokenRow
	err := db.WithTenant(ctx, w.pool, job.Args.SchoolID, db.Actor{Action: "invitation.sent"}, func(tx pgx.Tx) (err error) {
		i, err = sqlc.New(tx).SetInvitationToken(ctx, sqlc.SetInvitationTokenParams{ID: job.Args.InvitationID, TokenHash: access.HashToken(token), ExpiresAt: &expires})
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // withdrawn or accepted since
	}
	if err != nil {
		return err
	}
	subject, news := i.School+" has invited you", i.School+" has invited you to its school account. Use this link to join."
	switch {
	case i.Takeover:
		subject, news = "Take over "+i.School, "You are invited to run "+i.School+"'s account as its only School Admin. When you accept, everyone who is School Admin now stops being one. Use this link."
	case i.HandsOver != "":
		subject, news = "Take over "+i.School, i.HandsOver+" would like you to take over as School Admin of "+i.School+". When you accept, their admin role ends. Use this link."
	}
	return mail.Send(ctx, w.cfg, i.Email, subject,
		"Hello,\n\n"+news+" It works once and expires in 7 days.\n\n"+
			w.cfg.WebOrigin+"/invitation#"+url.QueryEscape(token)+"\n\nIf you don't know this school, ignore this email.")
}

// Announcement adds one email job per reader, so a failure repeats one email and not all of them.
type Announcement struct {
	SchoolID       uuid.UUID `json:"school_id"`
	AnnouncementID uuid.UUID `json:"announcement_id"`
}

func (Announcement) Kind() string { return "announcement" }

type announcementWorker struct {
	river.WorkerDefaults[Announcement]
	pool *pgxpool.Pool
}

func (w *announcementWorker) Work(ctx context.Context, job *river.Job[Announcement]) error {
	return db.WithTenant(ctx, w.pool, job.Args.SchoolID, db.Actor{Action: "announcement.sent"}, func(tx pgx.Tx) error {
		readers, err := sqlc.New(tx).ListAnnouncementReaders(ctx, job.Args.AnnouncementID)
		if err != nil || len(readers) == 0 {
			return err
		}
		emails := make([]river.InsertManyParams, len(readers))
		for i, r := range readers {
			emails[i].Args = AnnouncementEmail{job.Args.SchoolID, job.Args.AnnouncementID, r.ID}
		}
		if _, err := river.ClientFromContext[pgx.Tx](ctx).InsertManyTx(ctx, tx, emails); err != nil {
			return err
		}
		// Finish in the same transaction as the inserts: both happen, or neither. River's tables belong to the login role.
		if _, err := tx.Exec(ctx, `reset role`); err != nil {
			return err
		}
		_, err = river.JobCompleteTx[*riverpgxv5.Driver](ctx, tx, job)
		return err
	})
}

type AnnouncementEmail struct {
	SchoolID       uuid.UUID `json:"school_id"`
	AnnouncementID uuid.UUID `json:"announcement_id"`
	UserID         uuid.UUID `json:"user_id"`
}

func (AnnouncementEmail) Kind() string { return "announcement_email" }

type announcementEmailWorker struct {
	river.WorkerDefaults[AnnouncementEmail]
	pool *pgxpool.Pool
	cfg  config.Config
}

func (w *announcementEmailWorker) Work(ctx context.Context, job *river.Job[AnnouncementEmail]) error {
	var a sqlc.GetAnnouncementRow
	err := db.WithTenant(ctx, w.pool, job.Args.SchoolID, db.Actor{Action: "announcement.sent"}, func(tx pgx.Tx) (err error) {
		a, err = sqlc.New(tx).GetAnnouncement(ctx, job.Args.AnnouncementID)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // removed since
	}
	if err != nil {
		return err
	}
	user, err := sqlc.New(w.pool).GetUser(ctx, job.Args.UserID)
	if err != nil {
		return err
	}
	return mail.Send(ctx, w.cfg, user.Email, a.School+": "+a.Title,
		"Hello "+user.Name+",\n\n"+a.Body+"\n\n"+a.School+"\n"+w.cfg.WebOrigin+"/announcements")
}

// AdmissionEmail tells a family that their application has moved.
type AdmissionEmail struct {
	SchoolID uuid.UUID `json:"school_id"`
	EventID  uuid.UUID `json:"event_id"`
}

func (AdmissionEmail) Kind() string { return "admission_email" }

type admissionEmailWorker struct {
	river.WorkerDefaults[AdmissionEmail]
	pool *pgxpool.Pool
	cfg  config.Config
}

func (w *admissionEmailWorker) Work(ctx context.Context, job *river.Job[AdmissionEmail]) error {
	var e sqlc.GetAdmissionEmailRow
	err := db.WithTenant(ctx, w.pool, job.Args.SchoolID, db.Actor{Action: "admission.emailed"}, func(tx pgx.Tx) (err error) {
		e, err = sqlc.New(tx).GetAdmissionEmail(ctx, job.Args.EventID)
		return err
	})
	if err != nil || e.Email == "" {
		return err
	}
	news := map[string]string{
		"review":   "The school is looking at the application.",
		"waitlist": "All the seats are taken for now, so the application is on the waiting list.",
		"offered":  "The school is pleased to offer a place. Please accept it at the school office by " + e.OfferUntil + ".",
		"rejected": "We are sorry that the school can't offer a place this time.",
	}[e.Status]
	if e.Status == "interview" && e.InterviewAt != nil {
		news = "The school would like to meet you and " + e.Name + " on " + e.InterviewAt.In(people.India).Format("Monday, 2 January 2006 at 3:04 pm") + "."
	}
	if e.Message != "" {
		news += "\n\n" + e.Message
	}
	return mail.Send(ctx, w.cfg, e.Email, e.School+": application "+e.Number, "Hello "+e.Guardian+",\n\nThis is about "+e.Name+"'s application for "+e.Year+".\n\n"+news+
		"\n\nSee how it is going, with the number "+e.Number+" and your mobile number:\n"+w.cfg.WebOrigin+"/s/"+e.Code+"/application\n\n"+e.School)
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

// OverdueFees reminds families about fees past their due date.
type OverdueFees struct{}

func (OverdueFees) Kind() string { return "overdue_fees" }

type overdueFeesWorker struct {
	river.WorkerDefaults[OverdueFees]
	pool *pgxpool.Pool
}

func (w *overdueFeesWorker) Work(ctx context.Context, _ *river.Job[OverdueFees]) error {
	return sqlc.New(w.pool).RemindOverdue(ctx, people.Today())
}

// OverdueBooks reminds borrowers about library books past their due date.
type OverdueBooks struct{}

func (OverdueBooks) Kind() string { return "overdue_books" }

type overdueBooksWorker struct {
	river.WorkerDefaults[OverdueBooks]
	pool *pgxpool.Pool
}

func (w *overdueBooksWorker) Work(ctx context.Context, _ *river.Job[OverdueBooks]) error {
	return sqlc.New(w.pool).RemindLoans(ctx, people.Today())
}

// OpenPayments asks the gateway about online payments whose end we haven't heard.
type OpenPayments struct{}

func (OpenPayments) Kind() string { return "open_payments" }

type openPaymentsWorker struct {
	river.WorkerDefaults[OpenPayments]
	pool *pgxpool.Pool
	cfg  config.Config
}

// Timeout allows for a slow gateway. Whatever is left waits for the next run.
func (w *openPaymentsWorker) Timeout(*river.Job[OpenPayments]) time.Duration { return 9 * time.Minute }

func (w *openPaymentsWorker) Work(ctx context.Context, _ *river.Job[OpenPayments]) error {
	return fees.CheckOpenPayments(ctx, w.pool, w.cfg)
}

func daily(job river.JobArgs) *river.PeriodicJob { return every(24*time.Hour, job) }

func every(d time.Duration, job river.JobArgs) *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(d),
		func() (river.JobArgs, *river.InsertOpts) { return job, nil }, &river.PeriodicJobOpts{RunOnStart: true})
}

// NewQueue can add jobs but never runs them. The API uses it.
func NewQueue(pool *pgxpool.Pool) (*Client, error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{})
}

func NewWorker(pool *pgxpool.Pool, cfg config.Config) (*Client, error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &passwordResetWorker{pool: pool, cfg: cfg})
	river.AddWorker(workers, &invitationWorker{pool: pool, cfg: cfg})
	river.AddWorker(workers, &announcementWorker{pool: pool})
	river.AddWorker(workers, &announcementEmailWorker{pool: pool, cfg: cfg})
	river.AddWorker(workers, &admissionEmailWorker{pool: pool, cfg: cfg})
	river.AddWorker(workers, &cleanupWorker{pool: pool})
	river.AddWorker(workers, &overdueFeesWorker{pool: pool})
	river.AddWorker(workers, &overdueBooksWorker{pool: pool})
	river.AddWorker(workers, &openPaymentsWorker{pool: pool, cfg: cfg})
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		// Rebuilding indexes needs table ownership, which this role doesn't have.
		ReindexerSchedule: river.NeverSchedule(),
		PeriodicJobs:      []*river.PeriodicJob{daily(Cleanup{}), daily(OverdueFees{}), daily(OverdueBooks{}), every(10*time.Minute, OpenPayments{})},
	})
}
