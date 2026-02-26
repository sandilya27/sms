-- +goose Up

create extension if not exists btree_gist; -- lets constraints forbid overlapping dates and times

-- "Today" must mean today in India, also between midnight and 5:30 when UTC is a day behind.
alter role app set timezone to 'Asia/Kolkata';

alter table schools add column attendance_mode text not null default 'day' check (attendance_mode in ('day', 'period'));
grant update (attendance_mode) on schools to app_school;

-- ---------------------------------------------------------------- Timetable

-- One set of periods for the whole school. Breaks are the gaps between them.
create table periods (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  name       text not null check (name <> ''),
  starts_at  time not null,
  ends_at    time not null check (ends_at > starts_at),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  constraint periods_overlap exclude using gist (school_id with =, tsrange(date '2000-01-01' + starts_at, date '2000-01-01' + ends_at) with &&)
);
create unique index periods_name on periods (school_id, lower(name));

alter table teaching_assignments
  add constraint assignments_section unique (school_id, id, section_id),
  add constraint assignments_teacher unique (school_id, id, employee_id);

-- A lesson uses a teaching assignment. If the subject gets a new teacher, their lessons follow,
-- unless that teacher is already busy at one of those times.
create table timetable_slots (
  id            uuid primary key default gen_random_uuid(),
  school_id     uuid not null references schools,
  year_id       uuid not null,
  section_id    uuid not null,
  day           int not null check (day between 1 and 7), -- 1 is Monday
  period_id     uuid not null,
  assignment_id uuid not null,
  employee_id   uuid not null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (school_id, id, period_id),
  constraint slots_section_free unique (school_id, section_id, day, period_id),
  constraint slots_teacher_free unique (school_id, year_id, day, period_id, employee_id),
  foreign key (school_id, section_id, year_id) references sections (school_id, id, year_id),
  foreign key (school_id, period_id) references periods (school_id, id),
  foreign key (school_id, assignment_id, section_id) references teaching_assignments (school_id, id, section_id),
  foreign key (school_id, assignment_id, employee_id) references teaching_assignments (school_id, id, employee_id) on update cascade
);
create index on timetable_slots (employee_id);
create index on timetable_slots (assignment_id);

create table cover_lessons (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  slot_id     uuid not null,
  period_id   uuid not null,
  date        date not null,
  employee_id uuid not null, -- who covers
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  constraint cover_once unique (school_id, slot_id, date),
  constraint cover_teacher_free unique (school_id, date, period_id, employee_id),
  foreign key (school_id, slot_id, period_id) references timetable_slots (school_id, id, period_id) on delete cascade,
  foreign key (school_id, employee_id) references employees (school_id, id)
);

-- ---------------------------------------------------------------- Leave

create table leave_requests (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  student_id   uuid,
  employee_id  uuid,
  kind         text not null check (kind in ('sick', 'casual', 'earned', 'family', 'other')),
  from_date    date not null,
  to_date      date not null check (to_date >= from_date),
  reason       text not null check (reason <> ''),
  status       text not null default 'pending' check (status in ('pending', 'approved', 'rejected', 'cancelled')),
  note         text not null default '',
  requested_by uuid not null references users,
  decided_by   uuid references users,
  decided_at   timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id),
  check (num_nonnulls(student_id, employee_id) = 1),
  constraint leave_student_overlap exclude using gist (student_id with =, daterange(from_date, to_date, '[]') with &&) where (status in ('pending', 'approved')),
  constraint leave_employee_overlap exclude using gist (employee_id with =, daterange(from_date, to_date, '[]') with &&) where (status in ('pending', 'approved')),
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, employee_id) references employees (school_id, id)
);
create index on leave_requests (school_id, status, from_date);

-- ---------------------------------------------------------------- Attendance

-- A register is one section on one day, or in one period of it.
create table attendance_registers (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  section_id uuid not null,
  date       date not null,
  period_id  uuid, -- null: the whole day
  marked_by  uuid not null references users,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id, date),
  constraint registers_once unique nulls not distinct (school_id, section_id, date, period_id),
  foreign key (school_id, section_id) references sections (school_id, id),
  foreign key (school_id, period_id) references periods (school_id, id)
);

-- One mark per student per day, or per period. "Excused" is not stored: an absence is
-- excused when approved leave covers the date, so the two can't disagree.
create table student_attendance (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  register_id uuid not null,
  student_id  uuid not null,
  date        date not null,
  period_id   uuid,
  status      text not null check (status in ('present', 'absent', 'late')),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  constraint student_marked_once unique nulls not distinct (school_id, student_id, date, period_id),
  foreign key (school_id, register_id, date) references attendance_registers (school_id, id, date),
  foreign key (school_id, student_id) references students (school_id, id)
);
create index on student_attendance (register_id);

create table staff_attendance (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  employee_id uuid not null,
  date        date not null,
  status      text not null check (status in ('present', 'absent', 'late', 'half_day')),
  marked_by   uuid not null references users,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  constraint staff_marked_once unique (school_id, employee_id, date),
  foreign key (school_id, employee_id) references employees (school_id, id)
);
create index on staff_attendance (school_id, date);

-- ---------------------------------------------------------------- Announcements

create table announcements (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  title      text not null check (title <> ''),
  body       text not null check (body <> ''),
  audience   text not null check (audience in ('everyone', 'staff', 'families', 'section')),
  section_id uuid,
  emailed    boolean not null default false,
  created_by uuid not null references users,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  check ((audience = 'section') = (section_id is not null)),
  foreign key (school_id, section_id) references sections (school_id, id)
);
create index on announcements (school_id, created_at desc);

-- `key` names the event, so repeating it can't notify someone twice.
create table notifications (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  user_id    uuid not null references users,
  key        text not null,
  title      text not null,
  href       text not null,
  read_at    timestamptz,
  created_at timestamptz not null default now(),
  constraint notified_once unique (school_id, user_id, key)
);
create index on notifications (school_id, user_id, created_at desc);
create index on notifications (school_id, key);

-- ---------------------------------------------------------------- Who may do what

create function teaches_section(p_section uuid) returns boolean language sql stable as $$
  select exists (
    select from teaching_assignments t join employees m on m.id = t.employee_id
    where t.section_id = p_section and m.user_id = current_app_user() and m.left_on is null)
$$;

create function covers_section(p_section uuid, p_date date) returns boolean language sql stable as $$
  select exists (
    select from cover_lessons c join timetable_slots s on s.id = c.slot_id join employees m on m.id = c.employee_id
    where s.section_id = p_section and c.date = p_date and m.user_id = current_app_user() and m.left_on is null)
$$;

create function student_on_leave(p_student uuid, p_date date) returns boolean language sql stable as $$
  select exists (select from leave_requests where student_id = p_student and status = 'approved' and p_date between from_date and to_date)
$$;

-- Why an employee can't teach on a date, or an empty text.
create function employee_away(p_employee uuid, p_date date) returns text language sql stable as $$
  select case
    when exists (select from leave_requests where employee_id = p_employee and status = 'approved' and p_date between from_date and to_date) then 'On leave'
    when exists (select from staff_attendance where employee_id = p_employee and date = p_date and status = 'absent') then 'Absent'
    else '' end
$$;

-- Nobody decides their own leave or their own child's. Class teachers decide for their class.
create function can_decide_leave(p_student uuid, p_employee uuid, p_scope int) returns boolean language sql stable as $$
  select case when p_student is null then
    p_scope >= 3 and not exists (select from employees where id = p_employee and user_id = current_app_user())
  else
    not can_see_student(p_student, 1) and (p_scope >= 3 or p_scope >= 2 and exists (
      select from enrollments e
      join academic_years y on y.id = e.year_id and current_date between y.starts_on and y.ends_on
      join teaching_assignments t on t.section_id = e.section_id and t.subject_id is null
      join employees m on m.id = t.employee_id
      where e.student_id = p_student and m.user_id = current_app_user() and m.left_on is null))
  end
$$;

create function in_audience(p_audience text, p_section uuid, p_user uuid) returns boolean language sql stable as $$
  select case p_audience
    when 'section' then
      exists (
        select from enrollments e join students s on s.id = e.student_id and s.left_on is null
        where e.section_id = p_section and (s.user_id = p_user or exists (
          select from student_guardians l join guardians g on g.id = l.guardian_id where l.student_id = s.id and g.user_id = p_user)))
      or exists (
        select from teaching_assignments t join employees m on m.id = t.employee_id
        where t.section_id = p_section and m.user_id = p_user and m.left_on is null)
    else exists (
      select from memberships m
      where m.user_id = p_user and (p_audience = 'everyone' or (m.role in ('parent', 'student')) = (p_audience = 'families')))
  end
$$;

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['periods', 'timetable_slots', 'cover_lessons', 'leave_requests', 'attendance_registers',
                           'student_attendance', 'staff_attendance', 'announcements', 'notifications'] loop
    execute format('alter table %I enable row level security', t);
    execute format('create policy tenant on %I to app_school using (school_id = current_school()) with check (school_id = current_school())', t);
    execute format('grant select, insert, update on %I to app_school', t);
    -- A mark's first value is already recorded with who took the register, so only changes are logged.
    if t <> 'notifications' then
      execute format('create trigger audit after %s update or delete on %I for each row execute function audit_row()',
                     case when t in ('student_attendance', 'staff_attendance') then '' else 'insert or' end, t);
    end if;
  end loop;
end $$;
-- +goose StatementEnd
grant delete on periods, timetable_slots, cover_lessons, announcements, notifications to app_school;

-- ---------------------------------------------------------------- Student sign-in

-- Students without an email address sign in with their school code and admission number.
alter table users
  alter column email drop not null,
  add column must_change_password boolean not null default false;
grant update (must_change_password) on users to app;

create function find_student_login(p_code text, p_admission_no text) returns uuid
language sql stable security definer set search_path = public, pg_temp as $$
  select u.id from students s
  join schools c on c.id = s.school_id and c.status = 'active'
  join users u on u.id = s.user_id and u.email is null
  where c.code = lower(p_code) and lower(s.admission_no) = lower(p_admission_no) and s.left_on is null
$$;

-- Gives a student in the current school an account, or a new password for the one they have.
-- It can only ever grant the student role, and never touches an account that has an email
-- address, because that person may also belong to other schools.
-- +goose StatementBegin
create function set_student_password(p_student uuid, p_password_hash text) returns boolean
language plpgsql security definer set search_path = public, pg_temp as $$
declare s students; person uuid;
begin
  select * into s from students where id = p_student and school_id = current_school() and left_on is null for update;
  if not found then return false; end if;
  person := s.user_id;
  if person is null then
    insert into users (name, password_hash, must_change_password) values (s.name, p_password_hash, true) returning id into person;
    update students set user_id = person, updated_at = now() where id = s.id;
  else
    update users set password_hash = p_password_hash, must_change_password = true, updated_at = now() where id = person and email is null;
    if not found then return false; end if;
    delete from sessions where user_id = person;
  end if;
  insert into memberships (school_id, user_id, role) values (s.school_id, person, 'student') on conflict do nothing;
  return true;
end $$;
-- +goose StatementEnd
revoke execute on function find_student_login(text, text), set_student_password(uuid, text) from public;
grant execute on function find_student_login(text, text) to app;
grant execute on function set_student_password(uuid, text) to app_school;

-- +goose Down
drop function find_student_login(text, text), set_student_password(uuid, text);
drop table notifications, announcements, staff_attendance, student_attendance, attendance_registers, leave_requests, cover_lessons, timetable_slots, periods cascade;
drop function teaches_section(uuid), covers_section(uuid, date), student_on_leave(uuid, date), employee_away(uuid, date),
  can_decide_leave(uuid, uuid, int), in_audience(text, uuid, uuid);
alter table teaching_assignments drop constraint assignments_section, drop constraint assignments_teacher;
alter table schools drop column attendance_mode;
alter table users drop column must_change_password; -- accounts without an email stay, so the column stays nullable
alter role app reset timezone;
