package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/jobs"
)

// These tests need the Postgres from compose.yaml. They use their own database.
var (
	cfg   config.Config
	pool  *pgxpool.Pool // the restricted `app` role
	owner *pgxpool.Pool
	srv   *httptest.Server
	green uuid.UUID
	mary  uuid.UUID
)

func TestMain(m *testing.M) {
	os.Exit(func() int {
		ctx := context.Background()
		cfg, _ = config.Load()
		name := fmt.Sprintf("sms_test_%d", time.Now().UnixNano())
		admin := must(pgx.Connect(ctx, cfg.OwnerURL))
		defer admin.Close(ctx)
		must(admin.Exec(ctx, "create database "+name))
		defer func() { must(admin.Exec(ctx, "drop database "+name+" with (force)")) }()

		cfg.OwnerURL, cfg.DatabaseURL = inDB(cfg.OwnerURL, name), inDB(cfg.DatabaseURL, name)
		check(db.Migrate(ctx, cfg.OwnerURL, cfg.DatabaseURL))
		check(db.Migrate(ctx, cfg.OwnerURL, cfg.DatabaseURL)) // running it again changes nothing
		owner = must(pgxpool.New(ctx, cfg.OwnerURL))
		defer owner.Close()
		seed := must(pgx.Connect(ctx, cfg.OwnerURL))
		check(Seed(ctx, seed))
		check(Seed(ctx, seed))
		seed.Close(ctx)
		check(owner.QueryRow(ctx, `select id from schools where code = 'greenfield'`).Scan(&green))
		check(owner.QueryRow(ctx, `select id from schools where code = 'st-marys'`).Scan(&mary))

		pool = must(pgxpool.New(ctx, cfg.DatabaseURL))
		defer pool.Close()
		_, handler, err := New(cfg, pool, must(jobs.NewQueue(pool)))
		check(err)
		srv = httptest.NewServer(handler)
		defer srv.Close()
		return m.Run()
	}())
}

func must[T any](v T, err error) T { check(err); return v }
func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed:", err) // open connections can hide a panic's message
		panic(err)
	}
}
func inDB(raw, name string) string { u := must(url.Parse(raw)); u.Path = "/" + name; return u.String() }

type client struct {
	t      *testing.T
	cookie *http.Cookie
}

func (c *client) do(method, path string, body, out any, headers ...string) int {
	c.t.Helper()
	b, _ := json.Marshal(body)
	req := must(http.NewRequest(method, srv.URL+"/api/v1"+path, bytes.NewReader(b)))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	res := must(http.DefaultClient.Do(req))
	defer res.Body.Close()
	for _, k := range res.Cookies() {
		c.cookie = k
	}
	raw := must(io.ReadAll(res.Body))
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			c.t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, raw)
		}
	}
	return res.StatusCode
}

func (c *client) want(status int, method, path string, body, out any) {
	c.t.Helper()
	if got := c.do(method, path, body, out); got != status {
		c.t.Fatalf("%s %s: got %d, want %d", method, path, got, status)
	}
}

func creds(email, password string) map[string]string {
	return map[string]string{"email": email, "password": password}
}

func signIn(t *testing.T, who string) *client {
	t.Helper()
	c := &client{t: t}
	c.want(204, "POST", "/auth/login", creds(who+"@demo.test", DemoPassword), nil)
	return c
}

// Every table with a school_id must be protected, including ones added later.
func TestEverySchoolTableIsProtected(t *testing.T) {
	rows := must(owner.Query(t.Context(), `
select c.relname, c.relrowsecurity,
  exists (select from pg_policies p where p.schemaname = 'public' and p.tablename = c.relname and 'app_school' = any (p.roles))
from pg_class c join pg_attribute a on a.attrelid = c.oid
where c.relnamespace = 'public'::regnamespace and c.relkind in ('r', 'p') and a.attname = 'school_id' and not a.attisdropped`))
	n := 0
	for rows.Next() {
		var table string
		var rls, policy bool
		check(rows.Scan(&table, &rls, &policy))
		if n++; !rls || !policy {
			t.Errorf("%s has a school_id but no row-level security policy", table)
		}
	}
	check(rows.Err())
	if n < 13 {
		t.Fatalf("found only %d school tables", n)
	}

	var bad []string
	check(owner.QueryRow(t.Context(), `
select coalesce(array_agg(k.conrelid::regclass || '.' || k.conname), '{}')
from pg_constraint k
join pg_attribute a on a.attrelid = k.conrelid  and a.attname = 'school_id'
join pg_attribute b on b.attrelid = k.confrelid and b.attname = 'school_id'
where k.contype = 'f' and not (a.attnum = any (k.conkey) and b.attnum = any (k.confkey))`).Scan(&bad))
	if len(bad) > 0 {
		t.Errorf("foreign keys that could link two schools: %v", bad)
	}
}

func TestSchoolsCannotTouchEachOther(t *testing.T) {
	ctx := t.Context()
	in := func(school uuid.UUID, fn func(pgx.Tx) error) error {
		return db.WithTenant(ctx, pool, school, db.Actor{Action: "test"}, fn)
	}
	count := func(tx pgx.Tx, sql string, args ...any) (n int) {
		t.Helper()
		if err := tx.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return
	}

	check(in(green, func(tx pgx.Tx) error {
		if n := count(tx, `select count(*) from academic_years where school_id = $1`, mary); n != 0 {
			t.Errorf("read %d of another school's rows", n)
		}
		if n := count(tx, `select count(*) from academic_years`); n < 2 {
			t.Errorf("own rows missing: %d", n)
		}
		if n := count(tx, `select count(*) from schools`); n != 1 {
			t.Errorf("sees %d schools", n)
		}
		if n := count(tx, `select count(id) from users where email = 'admin2@demo.test'`); n != 0 {
			t.Error("sees another school's people")
		}
		if n := count(tx, `select count(*) from audit_logs where school_id is distinct from $1`, green); n != 0 {
			t.Errorf("sees %d audit entries from elsewhere", n)
		}
		tag := must(tx.Exec(ctx, `update academic_years set name = 'stolen' where school_id = $1`, mary))
		if tag.RowsAffected() != 0 {
			t.Error("changed another school's row")
		}
		return nil
	}))

	for name, sql := range map[string]string{
		"insert into another school":   `insert into academic_years (school_id, name, starts_on, ends_on) values ('` + mary.String() + `', 'x', '2026-01-01', '2026-02-01')`,
		"move a row to another school": `update academic_years set school_id = '` + mary.String() + `'`,
		"rewrite the audit log":        `update audit_logs set action = 'nothing'`,
		"delete from the audit log":    `delete from audit_logs`,
		"forge an audit entry":         `insert into audit_logs (school_id, action) values ('` + green.String() + `', 'x')`,
		"read password hashes":         `select password_hash from users`,
		"read sessions":                `select * from sessions`,
		"give itself a role":           `insert into memberships (school_id, user_id, role) select '` + green.String() + `', id, 'school_admin' from users limit 1`,
	} {
		if err := in(green, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, sql); return err }); err == nil {
			t.Errorf("was able to %s", name)
		}
	}

	// A query that skips WithTenant gets nothing, and the school setting never leaks to the next user of a connection.
	for range 20 {
		if _, err := pool.Exec(ctx, `select * from academic_years`); err == nil {
			t.Fatal("the login role can read school data directly")
		}
	}
	check(pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		must(tx.Exec(ctx, `set local role app_school`))
		if n := count(tx, `select count(*) from academic_years`); n != 0 {
			t.Errorf("%d rows visible with no school set", n)
		}
		return nil
	}))
}

func TestPermissions(t *testing.T) {
	year := map[string]string{"name": "2027–28", "startsOn": "2027-04-01", "endsOn": "2028-03-31"}

	(&client{t: t}).want(401, "GET", "/academic-years", nil, nil)
	signIn(t, "teacher").want(200, "GET", "/academic-years", nil, nil)
	signIn(t, "teacher").want(403, "POST", "/academic-years", year, nil)
	signIn(t, "accounts").want(403, "GET", "/audit-logs", nil, nil)
	signIn(t, "admin").want(403, "GET", "/platform/schools", nil, nil)
	signIn(t, "owner").want(403, "GET", "/academic-years", nil, nil) // no school access by default

	admin := signIn(t, "admin")
	admin.want(201, "POST", "/academic-years", year, nil)
	admin.want(409, "POST", "/academic-years", year, nil)
	admin.want(422, "POST", "/academic-years", map[string]string{"name": "Backwards", "startsOn": "2026-04-01", "endsOn": "2025-04-01"}, nil)
	admin.want(422, "POST", "/academic-years", map[string]string{"name": "Bad", "startsOn": "2026-02-31", "endsOn": "2026-04-01"}, nil)

	var years []struct{ Name string }
	signIn(t, "admin2").want(200, "GET", "/academic-years", nil, &years)
	if len(years) != 3 {
		t.Errorf("the other school sees %d years, want its own 3", len(years))
	}

	var log []struct {
		Action, User string
		New          map[string]any
	}
	admin.want(200, "GET", "/audit-logs", nil, &log)
	found := map[string]bool{}
	for _, e := range log {
		found[e.Action+" by "+e.User] = true
	}
	for _, want := range []string{"academic_years:create insert by Kavita Menon", "permission.denied by Daniel Roy", "login.succeeded by Kavita Menon"} {
		if !found[want] {
			t.Errorf("audit log is missing %q", want)
		}
	}

	var schools []struct{ Code string }
	signIn(t, "owner").want(200, "GET", "/platform/schools", nil, &schools)
	if len(schools) != 2 {
		t.Errorf("Super Admin sees %d schools", len(schools))
	}
}

func TestSwitchingSchools(t *testing.T) {
	parent := signIn(t, "parent")
	parent.want(403, "GET", "/academic-years", nil, nil) // two schools, none chosen yet
	parent.want(204, "PUT", "/auth/school", map[string]any{"schoolId": mary}, nil)
	parent.want(200, "GET", "/academic-years", nil, nil)

	teacher := signIn(t, "teacher")
	teacher.want(404, "PUT", "/auth/school", map[string]any{"schoolId": mary}, nil)

	// Suspending a school ends access at once.
	must(owner.Exec(t.Context(), `update schools set status = 'suspended' where id = $1`, mary))
	defer owner.Exec(context.Background(), `update schools set status = 'active' where id = $1`, mary)
	parent.want(403, "GET", "/academic-years", nil, nil)
}

func TestLogin(t *testing.T) {
	c := &client{t: t}
	c.want(401, "POST", "/auth/login", creds("nobody@demo.test", "wrong"), nil)
	if got := c.do("POST", "/auth/login", creds("vice@demo.test", DemoPassword), nil, "Sec-Fetch-Site", "cross-site"); got != 403 {
		t.Errorf("cross-site login: %d", got)
	}
	c.want(204, "POST", "/auth/login", creds("VICE@demo.test", DemoPassword), nil)
	if !c.cookie.HttpOnly || c.cookie.SameSite != http.SameSiteLaxMode {
		t.Error("session cookie is not protected")
	}
}

func TestLockout(t *testing.T) {
	defer owner.Exec(context.Background(), `delete from auth_throttle`)
	// Parallel guesses must not get past the limit.
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := map[int]int{}
	for range 12 {
		wg.Go(func() {
			code := (&client{t: t}).do("POST", "/auth/login", creds("staff@demo.test", "wrong"), nil)
			mu.Lock()
			got[code]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if got[401] != 5 || got[429] != 7 {
		t.Errorf("got %v, want 5 refused and 7 blocked", got)
	}
	(&client{t: t}).want(429, "POST", "/auth/login", creds("staff@demo.test", DemoPassword), nil)
}

func TestPasswordReset(t *testing.T) {
	ctx := t.Context()
	defer owner.Exec(context.Background(), `update users u set password_hash = v.password_hash from users v where u.email = 'student@demo.test' and v.email = 'vice@demo.test'`)
	old := signIn(t, "student")
	c := &client{t: t}
	c.want(204, "POST", "/auth/reset-requests", map[string]string{"email": "student@demo.test"}, nil)
	c.want(204, "POST", "/auth/reset-requests", map[string]string{"email": "nobody@demo.test"}, nil)
	var queued int
	check(owner.QueryRow(ctx, `select count(*) from river_job where kind = 'password_reset'`).Scan(&queued))
	if queued != 1 {
		t.Fatalf("%d reset emails queued, want 1", queued)
	}

	var id uuid.UUID
	check(owner.QueryRow(ctx, `select id from users where email = 'student@demo.test'`).Scan(&id))
	link := must(auth.NewResetLink(ctx, sqlc.New(pool), cfg.WebOrigin, id))
	token := link[strings.Index(link, "#")+1:]
	c.want(422, "POST", "/auth/password", map[string]string{"token": token, "password": "short"}, nil)
	c.want(204, "POST", "/auth/password", map[string]string{"token": token, "password": "a-new-password"}, nil)
	c.want(400, "POST", "/auth/password", map[string]string{"token": token, "password": "a-new-password"}, nil)

	old.want(401, "GET", "/auth/me", nil, nil) // other sessions end
	c.want(401, "POST", "/auth/login", creds("student@demo.test", DemoPassword), nil)
	c.want(204, "POST", "/auth/login", creds("student@demo.test", "a-new-password"), nil)
	c.want(204, "POST", "/auth/logout", nil, nil)

	var leaked int
	check(owner.QueryRow(ctx, `select count(*) from audit_logs where old_row::text like '%argon2id%' or new_row::text like '%argon2id%'`).Scan(&leaked))
	if leaked != 0 {
		t.Errorf("%d audit entries contain a password hash", leaked)
	}
}

func TestWorkerSendsReset(t *testing.T) {
	ctx := t.Context()
	worker := must(jobs.NewWorker(pool, cfg))
	check(worker.Start(ctx))
	defer worker.Stop(context.Background())
	var id uuid.UUID
	check(owner.QueryRow(ctx, `select id from users where email = 'accounts@demo.test'`).Scan(&id))
	must(worker.Insert(ctx, jobs.PasswordReset{UserID: id}, nil))
	for range 100 {
		var done bool
		check(owner.QueryRow(ctx, `select exists (select from river_job where state = 'completed' and kind = 'password_reset' and args ->> 'user_id' = $1)
			and exists (select from river_job where state = 'completed' and kind = 'cleanup')`, id.String()).Scan(&done))
		if done {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("jobs did not finish within 10 seconds")
}
