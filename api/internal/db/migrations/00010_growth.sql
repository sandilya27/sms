-- +goose Up

-- ---------------------------------------------------------------- Online payments

-- A school's own account with the payment gateway, so fees go straight to the school.
create table payment_accounts (
  id             uuid primary key default gen_random_uuid(),
  school_id      uuid not null unique references schools,
  key_id         text not null check (key_id <> ''),
  key_secret     bytea not null, -- both secrets are encrypted by the API
  webhook_secret bytea not null,
  enabled        boolean not null default true, -- off hides the pay button; payments already begun still count
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
alter table payment_accounts enable row level security;
create policy tenant on payment_accounts to app_school using (school_id = current_school()) with check (school_id = current_school());
grant select, insert, update on payment_accounts to app_school;
create trigger audit after insert or update or delete on payment_accounts for each row execute function audit_row('key_secret', 'webhook_secret');

-- The gateway's own page for an attempt. It is offered again until it expires, so one bill isn't paid in two tabs.
alter table payment_attempts
  add column gateway_id text not null default '',
  add column page_url   text not null default '',
  add column expires_at timestamptz;
grant update (gateway_id, page_url, expires_at) on payment_attempts to app_school;

-- Payments the gateway hasn't told us the end of, in every school. The worker asks about them.
create function open_payments() returns table (school_id uuid, attempt_id uuid, gateway_id text)
language sql stable security definer set search_path = public, pg_temp as $$
  select a.school_id, a.id, a.gateway_id from payment_attempts a
  where a.status = 'created' and a.gateway_id <> '' and a.created_at between now() - interval '7 days' and now() - interval '5 minutes'
  order by a.created_at limit 500
$$;
create index payment_attempts_open on payment_attempts (created_at) where status = 'created' and gateway_id <> '';
revoke execute on function open_payments() from public;
grant execute on function open_payments() to app;

-- ---------------------------------------------------------------- Handing over a school

-- Accepting a hand-over ends one admin's role. Accepting a takeover, made by a Super Admin, ends every other admin's.
alter table invitations
  add column hands_over uuid references users,
  add column takeover   text not null default ''; -- the Super Admin's reason, or empty
grant delete on invitations to app_platform;

drop function find_invitation(bytea);
create function find_invitation(p_token bytea)
returns table (email text, role text, school text, colours text, logo text, motto text, has_account boolean, hands_over text, takeover boolean)
language sql stable security definer set search_path = public, pg_temp as $$
  select i.email, i.role, s.name, s.colours, s.logo, s.motto, exists (select from users u where u.email = i.email),
    coalesce((select u.name from users u where u.id = i.hands_over), ''), i.takeover <> ''
  from invitations i join schools s on s.id = i.school_id
  where i.token_hash = p_token and i.accepted_at is null and i.expires_at > now() and s.status = 'active'
    and (i.takeover <> '' or i.hands_over is null or exists (select from memberships m where m.school_id = i.school_id and m.user_id = i.hands_over and m.role = 'school_admin'))
$$;
revoke execute on function find_invitation(bytea) from public;
grant execute on function find_invitation(bytea) to app;

-- +goose StatementBegin
create or replace function accept_invitation(p_token bytea, p_name text, p_password_hash text) returns boolean
language plpgsql security definer set search_path = public, pg_temp as $$
declare i invitations; person uuid;
begin
  select * into i from invitations where token_hash = p_token and accepted_at is null and expires_at > now();
  if not found then return false; end if;
  -- One change of admins at a time, in the same order as taking a role away.
  perform from schools where id = i.school_id and status = 'active' for update;
  if not found then return false; end if;
  select * into i from invitations where token_hash = p_token and accepted_at is null and expires_at > now() for update;
  if not found then return false; end if;
  -- Someone who is no longer an admin has nothing to hand over.
  if i.takeover = '' and i.hands_over is not null
    and not exists (select from memberships where school_id = i.school_id and user_id = i.hands_over and role = 'school_admin') then return false; end if;

  select id into person from users where email = i.email;
  if person is null then
    person := gen_random_uuid();
    perform set_config('app.user_id', person::text, true);
    insert into users (id, email, name, password_hash) values (person, i.email, p_name, p_password_hash);
  end if;
  perform set_config('app.user_id', person::text, true); -- so the audit log names them

  insert into memberships (school_id, user_id, role) values (i.school_id, person, i.role) on conflict do nothing;
  update employees set user_id = person, updated_at = now() where id = i.employee_id and user_id is null;
  update guardians set user_id = person, updated_at = now() where id = i.guardian_id and user_id is null;
  update invitations set accepted_at = now(), token_hash = null, updated_at = now() where id = i.id;

  if i.takeover <> '' then
    delete from memberships where school_id = i.school_id and role = 'school_admin' and user_id <> person;
    delete from invitations where school_id = i.school_id and role = 'school_admin' and accepted_at is null; -- or an old admin could come back
  elsif i.hands_over is not null then
    delete from memberships where school_id = i.school_id and role = 'school_admin' and user_id = i.hands_over and user_id <> person;
  end if;
  return true;
end $$;
-- +goose StatementEnd

-- +goose Down
drop function open_payments();
drop table payment_accounts;
drop index payment_attempts_open;
alter table payment_attempts drop column gateway_id, drop column page_url, drop column expires_at;
revoke delete on invitations from app_platform;
drop function find_invitation(bytea);
create function find_invitation(p_token bytea)
returns table (email text, role text, school text, colours text, logo text, motto text, has_account boolean)
language sql stable security definer set search_path = public, pg_temp as $$
  select i.email, i.role, s.name, s.colours, s.logo, s.motto, exists (select from users u where u.email = i.email)
  from invitations i join schools s on s.id = i.school_id
  where i.token_hash = p_token and i.accepted_at is null and i.expires_at > now() and s.status = 'active'
$$;
revoke execute on function find_invitation(bytea) from public;
grant execute on function find_invitation(bytea) to app;
-- +goose StatementBegin
create or replace function accept_invitation(p_token bytea, p_name text, p_password_hash text) returns boolean
language plpgsql security definer set search_path = public, pg_temp as $$
declare i invitations; person uuid;
begin
  select * into i from invitations where token_hash = p_token and accepted_at is null and expires_at > now() for update;
  if not found or not exists (select from schools where id = i.school_id and status = 'active') then return false; end if;

  select id into person from users where email = i.email;
  if person is null then
    person := gen_random_uuid();
    perform set_config('app.user_id', person::text, true);
    insert into users (id, email, name, password_hash) values (person, i.email, p_name, p_password_hash);
  end if;
  perform set_config('app.user_id', person::text, true); -- so the audit log names them

  insert into memberships (school_id, user_id, role) values (i.school_id, person, i.role) on conflict do nothing;
  update employees set user_id = person, updated_at = now() where id = i.employee_id and user_id is null;
  update guardians set user_id = person, updated_at = now() where id = i.guardian_id and user_id is null;
  update invitations set accepted_at = now(), token_hash = null, updated_at = now() where id = i.id;
  return true;
end $$;
-- +goose StatementEnd
delete from invitations where accepted_at is null and (hands_over is not null or takeover <> ''); -- they would become plain invitations
alter table invitations drop column hands_over, drop column takeover;
