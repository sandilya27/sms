-- +goose Up

alter table schools
  add column phone   text not null default '',
  add column email   text not null default '',
  add column address text not null default '',
  add column city    text not null default '',
  add column state   text not null default '',
  add column pin     text not null default '' check (pin ~ '^([1-9][0-9]{5})?$');

create table school_applications (
  id            uuid primary key default gen_random_uuid(),
  school_name   text not null check (school_name <> ''),
  city          text not null,
  state         text not null,
  contact_name  text not null,
  email         text not null check (email = lower(email)),
  phone         text not null check (phone ~ '^\+91[6-9][0-9]{9}$'),
  status        text not null default 'pending' check (status in ('pending', 'approved', 'rejected')),
  reason        text not null default '',
  opened_school uuid references schools,
  created_at    timestamptz not null default now(),
  decided_at    timestamptz
);
create index on school_applications (status, created_at);

create table classes (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  name       text not null check (name <> ''),
  position   int not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id)
);
create unique index classes_name on classes (school_id, lower(name));

create table subjects (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  name       text not null check (name <> ''),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id)
);
create unique index subjects_name on subjects (school_id, lower(name));

create table sections (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  year_id    uuid not null,
  class_id   uuid not null,
  name       text not null check (name <> ''),
  capacity   int not null check (capacity between 1 and 500),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  unique (school_id, id, year_id),
  foreign key (school_id, year_id) references academic_years (school_id, id),
  foreign key (school_id, class_id) references classes (school_id, id)
);
create unique index sections_name on sections (school_id, year_id, class_id, lower(name));
create index on sections (class_id);

create table employees (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  user_id     uuid references users,
  employee_no text not null check (employee_no <> ''),
  name        text not null check (name <> ''),
  kind        text not null check (kind in ('teacher', 'staff')),
  job_title   text not null default '',
  phone       text not null check (phone ~ '^(\+91[6-9][0-9]{9})?$'),
  email       text not null default '' check (email = lower(email)),
  joined_on   date not null,
  left_on     date check (left_on >= joined_on),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (school_id, id),
  unique (school_id, user_id)
);
create unique index employees_number on employees (school_id, lower(employee_no));

create table students (
  id            uuid primary key default gen_random_uuid(),
  school_id     uuid not null references schools,
  user_id       uuid references users,
  admission_no  text not null check (admission_no <> ''),
  name          text not null check (name <> ''),
  date_of_birth date not null,
  gender        text not null check (gender in ('female', 'male', 'other')),
  address       text not null default '',
  admitted_on   date not null check (admitted_on > date_of_birth),
  left_on       date check (left_on >= admitted_on),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (school_id, id),
  unique (school_id, user_id)
);
create unique index students_number on students (school_id, lower(admission_no));
create index on students (school_id, name);

create table guardians (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  user_id    uuid references users,
  name       text not null check (name <> ''),
  phone      text not null check (phone ~ '^\+91[6-9][0-9]{9}$'),
  email      text not null default '' check (email = lower(email)),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id)
);
-- Same name and phone is the same person, so brothers and sisters share a guardian.
create unique index guardians_person on guardians (school_id, phone, lower(name));
create index on guardians (user_id);

create table student_guardians (
  school_id   uuid not null references schools,
  student_id  uuid not null,
  guardian_id uuid not null,
  relation    text not null check (relation in ('mother', 'father', 'guardian')),
  created_at  timestamptz not null default now(),
  primary key (school_id, student_id, guardian_id),
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, guardian_id) references guardians (school_id, id)
);
create index on student_guardians (guardian_id);

create table enrollments (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  student_id uuid not null,
  year_id    uuid not null,
  section_id uuid not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  unique (school_id, student_id, year_id), -- one section a year
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, section_id, year_id) references sections (school_id, id, year_id)
);
create index on enrollments (section_id);

create table teaching_assignments (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  section_id  uuid not null,
  employee_id uuid not null,
  subject_id  uuid, -- null: the class teacher
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (school_id, id),
  constraint assignments_one_teacher unique nulls not distinct (school_id, section_id, subject_id),
  foreign key (school_id, section_id) references sections (school_id, id),
  foreign key (school_id, employee_id) references employees (school_id, id),
  foreign key (school_id, subject_id) references subjects (school_id, id)
);
create index on teaching_assignments (employee_id);

create table invitations (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  email       text not null check (email = lower(email) and email <> ''),
  role        text not null check (role in ('school_admin', 'principal', 'vice_principal', 'teacher', 'accountant', 'parent', 'staff')),
  employee_id uuid,
  guardian_id uuid,
  token_hash  bytea unique, -- set by the worker when it sends the email
  expires_at  timestamptz,
  accepted_at timestamptz,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, employee_id) references employees (school_id, id),
  foreign key (school_id, guardian_id) references guardians (school_id, id)
);
create unique index invitations_open on invitations (school_id, email, role) where accepted_at is null;

-- Which students a person may see. Scopes match access.Scope: 1 own, 2 class, 3 school.
-- Each scope includes the smaller ones, so a teacher still sees their own children.
create function can_see_student(p_student uuid, p_scope int) returns boolean language sql stable as $$
  select p_scope >= 3
    or p_scope >= 2 and exists (
      select from enrollments e
      join academic_years y on y.id = e.year_id and y.ends_on >= current_date
      join teaching_assignments t on t.section_id = e.section_id
      join employees m on m.id = t.employee_id
      where e.student_id = p_student and m.user_id = current_app_user() and m.left_on is null)
    or p_scope >= 1 and (
      exists (select from students s where s.id = p_student and s.user_id = current_app_user())
      or exists (
        select from student_guardians l join guardians g on g.id = l.guardian_id
        where l.student_id = p_student and g.user_id = current_app_user()))
$$;

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['classes', 'subjects', 'sections', 'employees', 'students', 'guardians',
                           'student_guardians', 'enrollments', 'teaching_assignments', 'invitations'] loop
    execute format('alter table %I enable row level security', t);
    execute format('create policy tenant on %I to app_school using (school_id = current_school()) with check (school_id = current_school())', t);
    execute format('grant select, insert, update on %I to app_school', t);
    execute format('create trigger audit after insert or update or delete on %I for each row execute function audit_row(%s)', t,
                   case when t = 'invitations' then '''token_hash''' else '' end);
  end loop;
end $$;
-- +goose StatementEnd

-- People are marked as left, never deleted. These can go while nothing uses them.
grant delete on classes, subjects, sections, student_guardians, teaching_assignments, invitations to app_school;

-- School admins manage their own school's details and roles; the API checks who may.
grant update (name, colours, phone, email, address, city, state, pin, updated_at) on schools to app_school;
grant delete on memberships to app_school; -- only accept_invitation() adds them

create trigger audit after insert or update or delete on school_applications for each row execute function audit_row();
alter table school_applications enable row level security;
create policy apply on school_applications for insert to app with check (status = 'pending');
create policy platform on school_applications to app_platform using (true) with check (true);
grant insert (school_name, city, state, contact_name, email, phone) on school_applications to app;
grant select, update on school_applications to app_platform;

create policy open_school on schools for insert to app_platform with check (true);
create policy set_status on schools for update to app_platform using (true) with check (true);
grant insert (name, code, email, phone, city, state), update (status, updated_at) on schools to app_platform;

-- The Super Admin invites each school's first admin, and nobody else.
create policy first_admin on invitations to app_platform using (role = 'school_admin') with check (role = 'school_admin');
grant select, insert, update on invitations to app_platform;

-- Holding the emailed token is the only way to get a role, so no database role can add
-- memberships or accounts directly.
create function find_invitation(p_token bytea)
returns table (email text, role text, school text, colours text, has_account boolean)
language sql stable security definer set search_path = public, pg_temp as $$
  select i.email, i.role, s.name, s.colours, exists (select from users u where u.email = i.email)
  from invitations i join schools s on s.id = i.school_id
  where i.token_hash = p_token and i.accepted_at is null and i.expires_at > now() and s.status = 'active'
$$;

-- Returns false if the link no longer works. Name and password are used only for a new account.
-- +goose StatementBegin
create function accept_invitation(p_token bytea, p_name text, p_password_hash text) returns boolean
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
revoke execute on function find_invitation(bytea), accept_invitation(bytea, text, text) from public;
grant execute on function find_invitation(bytea), accept_invitation(bytea, text, text) to app;

-- +goose Down
drop table invitations, teaching_assignments, enrollments, student_guardians, guardians, students, employees, sections, subjects, classes, school_applications cascade;
drop function can_see_student(uuid, int), find_invitation(bytea), accept_invitation(bytea, text, text);
drop policy open_school on schools;
drop policy set_status on schools;
revoke insert, update on schools from app_platform;
revoke update on schools from app_school;
revoke delete on memberships from app_school;
alter table schools drop column phone, drop column email, drop column address, drop column city, drop column state, drop column pin;
