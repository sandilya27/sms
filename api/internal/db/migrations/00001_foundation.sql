-- +goose Up

-- `app` is the only role that logs in. It can do almost nothing until a transaction
-- switches to app_school (one school) or app_platform (Super Admin).
-- +goose StatementBegin
do $$
declare r text;
begin
  foreach r in array array['app', 'app_school', 'app_platform'] loop
    if not exists (select from pg_roles where rolname = r) then
      execute format('create role %I noinherit', r);
    end if;
  end loop;
end $$;
-- +goose StatementEnd
alter role app login;
grant app_school, app_platform to app with inherit false, set true;
grant usage on schema public to app, app_school, app_platform;

create table schools (
  id         uuid primary key default gen_random_uuid(),
  name       text not null check (name <> ''),
  code       text not null unique check (code ~ '^[a-z0-9-]{2,30}$'),
  colours    text not null default 'bottle' check (colours in ('bottle', 'maroon', 'navy', 'royal', 'plum', 'teal', 'rust', 'slate')),
  status     text not null default 'active' check (status in ('active', 'suspended')),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table users (
  id             uuid primary key default gen_random_uuid(),
  email          text not null unique check (email = lower(email)),
  name           text not null check (name <> ''),
  password_hash  text,
  is_super_admin boolean not null default false,
  status         text not null default 'active' check (status in ('active', 'suspended')),
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);

create table memberships (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  user_id    uuid not null references users,
  role       text not null check (role in ('school_admin', 'principal', 'vice_principal', 'teacher', 'accountant', 'student', 'parent', 'staff')),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  unique (school_id, user_id, role) -- a teacher can also be a parent
);
create index on memberships (user_id);

create table sessions (
  token_hash       bytea primary key,
  user_id          uuid not null references users,
  active_school_id uuid references schools,
  ip               text not null,
  user_agent       text not null,
  created_at       timestamptz not null default now(),
  expires_at       timestamptz not null
);
create index on sessions (user_id);
create index on sessions (expires_at);

create table auth_tokens (
  token_hash bytea primary key,
  user_id    uuid not null references users,
  expires_at timestamptz not null,
  used_at    timestamptz
);
create index on auth_tokens (user_id);

create table auth_throttle (
  key          text primary key,
  attempts     int not null,
  window_ends  timestamptz not null
);

create table academic_years (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  name       text not null check (name <> ''),
  starts_on  date not null,
  ends_on    date not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  check (ends_on > starts_on),
  unique (school_id, id),
  unique (school_id, name)
);

create table audit_logs (
  id         bigint generated always as identity primary key,
  school_id  uuid,
  user_id    uuid,
  request_id text,
  action     text not null,
  table_name text,
  row_id     uuid,
  old_row    jsonb,
  new_row    jsonb,
  created_at timestamptz not null default now()
);
create index on audit_logs (school_id, id desc);

-- Trigger arguments name the columns whose values must never reach the log.
-- +goose StatementBegin
create function audit_row() returns trigger
language plpgsql security definer set search_path = public, pg_temp as $$
declare
  o jsonb; n jsonb; r jsonb; col text; changed boolean;
begin
  if tg_op <> 'INSERT' then o := to_jsonb(old); end if;
  if tg_op <> 'DELETE' then n := to_jsonb(new); end if;
  if o = n then return null; end if;

  foreach col in array coalesce(tg_argv, '{}') loop
    changed := (o -> col) is distinct from (n -> col);
    if o is not null then o := jsonb_set(o, array[col], '"[hidden]"'); end if;
    if n is not null then n := jsonb_set(n, array[col], case when changed then '"[changed]"'::jsonb else '"[hidden]"'::jsonb end); end if;
  end loop;

  r := coalesce(n, o);
  insert into audit_logs (school_id, user_id, request_id, action, table_name, row_id, old_row, new_row)
  values (
    (case when tg_table_name = 'schools' then r ->> 'id' else r ->> 'school_id' end)::uuid,
    nullif(current_setting('app.user_id', true), '')::uuid,
    nullif(current_setting('app.request_id', true), ''),
    coalesce(nullif(current_setting('app.action', true), ''), 'system') || ' ' || lower(tg_op),
    tg_table_name, (r ->> 'id')::uuid, o, n
  );
  return null;
end $$;
-- +goose StatementEnd

-- For events that change no row, such as a failed login.
-- +goose StatementBegin
create function audit_event(p_action text, p_user_id uuid, p_school_id uuid, p_request_id text, p_detail jsonb) returns void
language sql security definer set search_path = public, pg_temp as $$
  insert into audit_logs (school_id, user_id, request_id, action, new_row)
  values (p_school_id, p_user_id, p_request_id, p_action, p_detail);
$$;
-- +goose StatementEnd
revoke execute on function audit_row(), audit_event(text, uuid, uuid, text, jsonb) from public;
grant execute on function audit_event(text, uuid, uuid, text, jsonb) to app;

create trigger audit after insert or update or delete on schools        for each row execute function audit_row();
create trigger audit after insert or update or delete on users          for each row execute function audit_row('password_hash');
create trigger audit after insert or update or delete on memberships    for each row execute function audit_row();
create trigger audit after insert or update or delete on academic_years for each row execute function audit_row();

-- With no school set this is null, so policies match no rows.
create function current_school() returns uuid language sql stable
  return nullif(current_setting('app.school_id', true), '')::uuid;
create function current_app_user() returns uuid language sql stable
  return nullif(current_setting('app.user_id', true), '')::uuid;

alter table schools        enable row level security;
alter table users          enable row level security;
alter table memberships    enable row level security;
alter table academic_years enable row level security;
alter table audit_logs     enable row level security;

-- One school at a time.
create policy tenant on schools        to app_school using (id = current_school());
create policy tenant on memberships    to app_school using (school_id = current_school()) with check (school_id = current_school());
create policy tenant on academic_years to app_school using (school_id = current_school()) with check (school_id = current_school());
create policy tenant on audit_logs     for select to app_school using (school_id = current_school());
create policy tenant on users          for select to app_school
  using (exists (select from memberships m where m.user_id = users.id and m.school_id = current_school()));

-- Super Admin reads across schools.
create policy platform on schools     for select to app_platform using (true);
create policy platform on users       for select to app_platform using (true);
create policy platform on memberships for select to app_platform using (true);
create policy platform on audit_logs  for select to app_platform using (true);

-- Login, before a school is chosen.
create policy login on users       to app using (true);
create policy own   on memberships for select to app using (user_id = current_app_user());
create policy own   on schools     for select to app
  using (exists (select from memberships m where m.school_id = schools.id and m.user_id = current_app_user()));

grant select, insert, update, delete on sessions, auth_tokens, auth_throttle to app;
grant select on users, memberships, schools to app;
grant update (password_hash, updated_at) on users to app;

grant select on schools, memberships, audit_logs to app_school;
grant select (id, name, email) on users to app_school;
grant select, insert, update on academic_years to app_school;

grant select on schools, memberships, audit_logs to app_platform;
grant select (id, name, email, status, is_super_admin, created_at) on users to app_platform;

-- +goose Down
drop table academic_years, audit_logs, auth_throttle, auth_tokens, sessions, memberships, users, schools cascade;
drop function audit_row(), audit_event(text, uuid, uuid, text, jsonb), current_school(), current_app_user();
revoke usage on schema public from app, app_school, app_platform;
