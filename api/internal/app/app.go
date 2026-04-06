// Package app assembles the API from its modules.
package app

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sandilya27/sms/api/internal/academics"
	"github.com/sandilya27/sms/api/internal/admissions"
	"github.com/sandilya27/sms/api/internal/attendance"
	"github.com/sandilya27/sms/api/internal/audit"
	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/exams"
	"github.com/sandilya27/sms/api/internal/facilities"
	"github.com/sandilya27/sms/api/internal/fees"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/jobs"
	"github.com/sandilya27/sms/api/internal/leave"
	"github.com/sandilya27/sms/api/internal/library"
	"github.com/sandilya27/sms/api/internal/notices"
	"github.com/sandilya27/sms/api/internal/payroll"
	"github.com/sandilya27/sms/api/internal/people"
	"github.com/sandilya27/sms/api/internal/platform"
	"github.com/sandilya27/sms/api/internal/reports"
	"github.com/sandilya27/sms/api/internal/school"
	"github.com/sandilya27/sms/api/internal/timetable"
)

// New builds every route. pool and queue may be nil when only the API description is needed.
func New(cfg config.Config, pool *pgxpool.Pool, queue *jobs.Client) (httpapi.Router, http.Handler, error) {
	r, handler, err := httpapi.New(cfg, pool)
	if err != nil {
		return r, nil, err
	}
	auth.Routes(r, cfg, auth.Service{Pool: pool, QueueReset: func(ctx context.Context, user uuid.UUID) error {
		_, err := queue.Insert(ctx, jobs.PasswordReset{UserID: user}, nil)
		return err
	}})
	academics.Routes(r)
	audit.Routes(r)
	platform.Routes(r, queue)
	people.Routes(r)
	school.Routes(r, queue)
	timetable.Routes(r)
	attendance.Routes(r)
	leave.Routes(r)
	notices.Routes(r, queue)
	exams.Routes(r)
	fees.Routes(r, cfg)
	admissions.Routes(r, queue)
	payroll.Routes(r)
	library.Routes(r)
	facilities.Routes(r)
	reports.Routes(r)
	return r, handler, nil
}
