// Package db opens connections, runs migrations and confines transactions to one school.
package db

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Actor is who is doing what. The audit triggers read it.
type Actor struct {
	UserID    uuid.UUID
	RequestID string
	Action    string
}

// SetActor applies until the transaction ends.
func SetActor(ctx context.Context, tx pgx.Tx, a Actor) error {
	user := ""
	if a.UserID != uuid.Nil {
		user = a.UserID.String()
	}
	_, err := tx.Exec(ctx, `select set_config('app.user_id', $1, true), set_config('app.request_id', $2, true), set_config('app.action', $3, true)`,
		user, a.RequestID, a.Action)
	return err
}

// EnterSchool limits the rest of the transaction to one school's rows.
func EnterSchool(ctx context.Context, tx pgx.Tx, school uuid.UUID) error {
	if _, err := tx.Exec(ctx, `select set_config('app.school_id', $1, true)`, school.String()); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `set local role app_school`)
	return err
}

// EnterPlatform lets the rest of the transaction read across schools.
func EnterPlatform(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `set local role app_platform`)
	return err
}

// Connect opens the app's pool. Postgres's JIT is off: compiling a query takes longer than running any of ours.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.RuntimeParams["jit"] = "off"
	return pgxpool.NewWithConfig(ctx, cfg)
}

// WithTenant runs fn in a transaction that can only see one school. Background jobs
// use it; HTTP routes get the same from httpapi.Route.
func WithTenant(ctx context.Context, pool *pgxpool.Pool, school uuid.UUID, a Actor, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := SetActor(ctx, tx, a); err != nil {
			return err
		}
		if err := EnterSchool(ctx, tx, school); err != nil {
			return err
		}
		return fn(tx)
	})
}

// Migrate updates the schema as the owner, then sets the `app` login password to
// the one in appURL.
func Migrate(ctx context.Context, ownerURL, appURL string) error {
	if ownerURL == "" {
		return errors.New("DATABASE_OWNER_URL is not set")
	}
	pool, err := pgxpool.New(ctx, ownerURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, files)
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return err
	}

	jobs, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return err
	}
	if _, err := jobs.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return err
	}

	u, err := url.Parse(appURL)
	if err != nil {
		return errors.New("DATABASE_URL is not a valid URL")
	}
	password, ok := u.User.Password()
	if !ok || u.User.Username() != "app" {
		return errors.New("DATABASE_URL must log in as app, with a password")
	}
	// DDL takes no parameters, so Postgres does the quoting.
	var alter string
	if err := pool.QueryRow(ctx, `select format('alter role app password %L', $1::text)`, password).Scan(&alter); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, alter); err != nil {
		return errors.New("could not set the app role's password")
	}
	// River's insert touches `kind` when a job is already queued.
	_, err = pool.Exec(ctx, `
do $$
declare t text;
begin
  for t in select tablename from pg_tables where schemaname = 'public' and tablename like 'river\_%' and tablename <> 'river_migration' loop
    execute format('grant select, insert, update, delete on %I to app', t);
    if t = 'river_job' then execute 'grant select, insert, update (kind) on river_job to app_school, app_platform'; end if;
  end loop;
end $$;
grant select on river_migration to app;
grant usage on sequence river_job_id_seq to app, app_school, app_platform;`)
	if err != nil {
		return fmt.Errorf("granting job tables: %w", err)
	}
	return nil
}
