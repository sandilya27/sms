package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/auth"
)

// DemoPassword is shared by every demo account. Seed refuses to run in production.
const DemoPassword = "demo-school-2026"

// Seed adds two demo schools with one person per role. It is safe to run again.
func Seed(ctx context.Context, owner *pgx.Conn) error {
	hash := auth.HashPassword(DemoPassword)
	return pgx.BeginFunc(ctx, owner, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `select set_config('app.action', 'seed', true)`)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
insert into schools (name, code, colours, created_at) values
  ('Greenfield Public School', 'greenfield', 'bottle', '2026-02-02'),
  ('St. Mary''s High School', 'st-marys', 'maroon', '2026-02-03')
on conflict (code) do nothing`); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
insert into academic_years (school_id, name, starts_on, ends_on)
select id, y.name, y.starts_on::date, y.ends_on::date from schools,
  (values ('2026–27', '2026-04-01', '2027-03-31'), ('2025–26', '2025-04-01', '2026-03-31'), ('2024–25', '2024-04-01', '2025-03-31')) y (name, starts_on, ends_on)
where code in ('greenfield', 'st-marys')
on conflict (school_id, name) do nothing`); err != nil {
			return err
		}
		for _, p := range []struct {
			email, name string
			super       bool
			roles       map[string]string // school code: role
		}{
			{"owner@demo.test", "Platform Owner", true, nil},
			{"admin@demo.test", "Kavita Menon", false, map[string]string{"greenfield": "school_admin"}},
			{"principal@demo.test", "Thomas Iyer", false, map[string]string{"greenfield": "principal"}},
			{"vice@demo.test", "Farah Khan", false, map[string]string{"greenfield": "vice_principal"}},
			{"teacher@demo.test", "Daniel Roy", false, map[string]string{"greenfield": "teacher"}},
			{"accounts@demo.test", "Meera Joshi", false, map[string]string{"greenfield": "accountant"}},
			{"student@demo.test", "Aarav Nair", false, map[string]string{"greenfield": "student"}},
			{"parent@demo.test", "Sunita Nair", false, map[string]string{"greenfield": "parent", "st-marys": "parent"}},
			{"staff@demo.test", "Joseph Paul", false, map[string]string{"greenfield": "staff"}},
			{"admin2@demo.test", "Grace D'Souza", false, map[string]string{"st-marys": "school_admin"}},
		} {
			if _, err = tx.Exec(ctx, `insert into users (email, name, password_hash, is_super_admin) values ($1, $2, $3, $4) on conflict (email) do nothing`,
				p.email, p.name, hash, p.super); err != nil {
				return err
			}
			for school, role := range p.roles {
				if _, err = tx.Exec(ctx, `
insert into memberships (school_id, user_id, role)
select s.id, u.id, $3 from schools s, users u where s.code = $1 and u.email = $2
on conflict do nothing`, school, p.email, role); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
