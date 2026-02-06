// Command api is the whole backend: the API, the worker, migrations and setup.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sandilya27/sms/api/internal/app"
	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/jobs"
)

const usage = `usage: api <command>

  serve                        run the API
  work                         run background jobs
  migrate                      update the database schema
  seed                         add demo schools and accounts (never in production)
  create-admin <email> <name>  create a Super Admin and print a link to set the password
  openapi                      print the API description`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch args[0] {
	case "serve":
		return serve(ctx, cfg)
	case "work":
		return work(ctx, cfg)
	case "migrate":
		return db.Migrate(ctx, cfg.OwnerURL, cfg.DatabaseURL)
	case "seed":
		if cfg.Production {
			return errors.New("seed adds accounts with a published password, so it won't run in production")
		}
		return withOwner(ctx, cfg, func(c *pgx.Conn) error { return app.Seed(ctx, c) })
	case "create-admin":
		if len(args) < 3 {
			return errors.New(usage)
		}
		return withOwner(ctx, cfg, func(c *pgx.Conn) error { return createAdmin(ctx, cfg, c, args[1], strings.Join(args[2:], " ")) })
	case "openapi":
		r, _, err := app.New(cfg, nil, nil)
		if err != nil {
			return err
		}
		spec, err := r.API.OpenAPI().YAML()
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(spec)
		return err
	}
	return errors.New(usage)
}

func withOwner(ctx context.Context, cfg config.Config, fn func(*pgx.Conn) error) error {
	if cfg.OwnerURL == "" {
		return errors.New("DATABASE_OWNER_URL is not set")
	}
	conn, err := pgx.Connect(ctx, cfg.OwnerURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	return fn(conn)
}

func serve(ctx context.Context, cfg config.Config) error {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	queue, err := jobs.NewQueue(pool)
	if err != nil {
		return err
	}
	_, handler, err := app.New(cfg, pool, queue)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 2 * time.Minute}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("API ready", "addr", cfg.Addr)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	closing, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return srv.Shutdown(closing)
}

func work(ctx context.Context, cfg config.Config) error {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	client, err := jobs.NewWorker(pool, cfg)
	if err != nil {
		return err
	}
	if err := client.Start(context.WithoutCancel(ctx)); err != nil {
		return err
	}
	slog.Info("worker ready")
	<-ctx.Done()
	closing, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return client.Stop(closing)
}

func createAdmin(ctx context.Context, cfg config.Config, conn *pgx.Conn, email, name string) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `insert into users (email, name, is_super_admin) values (lower($1), $2, true) returning id`, email, name).Scan(&id); err != nil {
			return err
		}
		link, err := auth.NewResetLink(ctx, sqlc.New(tx), cfg.WebOrigin, id)
		if err != nil {
			return err
		}
		fmt.Println("Open this link within 30 minutes to set the password:\n" + link)
		return nil
	})
}
