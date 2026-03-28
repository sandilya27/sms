-- +goose Up

-- What someone looks after besides their role: a librarian is staff with the library duty.
alter table memberships
  add column duties text[] not null default '{}' check (duties <@ array['library', 'transport', 'hostel']),
  add check (duties = '{}' or role not in ('student', 'parent'));
grant update (duties, updated_at) on memberships to app_school;

-- The class a student is in now, such as "5 A".
create function current_section(p_student uuid) returns text language sql stable as $$
  select coalesce((select c.name || ' ' || x.name from enrollments e join academic_years y on y.id = e.year_id and current_date between y.starts_on and y.ends_on
    join sections x on x.id = e.section_id join classes c on c.id = x.class_id where e.student_id = p_student limit 1), '')
$$;

-- ---------------------------------------------------------------- Library

alter table schools
  add column library_days  int not null default 14 check (library_days between 1 and 180),
  add column library_limit int not null default 3 check (library_limit between 1 and 50); -- books a student may hold at once
grant update (library_days, library_limit) on schools to app_school;
alter table counters drop constraint counters_name_check, add constraint counters_name_check check (name in ('invoice', 'receipt', 'application', 'book'));

create table books (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  title      text not null check (title <> ''),
  author     text not null default '',
  isbn       text not null default '',
  category   text not null default '',
  shelf      text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id)
);
create index on books (school_id, title);

create table book_copies (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  book_id    uuid not null,
  number     text not null check (number <> ''), -- the accession number written in the book
  state      text not null default 'in_use' check (state in ('in_use', 'lost', 'withdrawn')),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, book_id) references books (school_id, id) on delete cascade
);
create unique index book_copies_number on book_copies (school_id, lower(number));
create index on book_copies (book_id);

create table loans (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  copy_id     uuid not null,
  student_id  uuid,
  employee_id uuid,
  lent_on     date not null,
  due_on      date not null check (due_on >= lent_on),
  returned_on date check (returned_on >= lent_on), -- or the day it was reported lost
  lost        boolean not null default false check (not lost or returned_on is not null),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (school_id, id),
  check (num_nonnulls(student_id, employee_id) = 1),
  foreign key (school_id, copy_id) references book_copies (school_id, id),
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, employee_id) references employees (school_id, id)
);
create unique index loans_copy_out on loans (copy_id) where returned_on is null;
create index on loans (copy_id);
create index on loans (student_id);
create index on loans (employee_id);
create index on loans (school_id, due_on) where returned_on is null;

-- Tells borrowers and their guardians, in every school, about books past their due date. Once for each due date.
create function remind_loans(p_today date) returns void
language sql security definer set search_path = public, pg_temp as $$
  insert into notifications (school_id, user_id, key, title, href)
  select distinct l.school_id, u.user_id, 'loan:' || l.id || ':' || l.due_on, b.title || ' was due back on ' || to_char(l.due_on, 'FMDD Mon') || coalesce(', borrowed by ' || s.name, ''), '/library/loans'
  from loans l join schools c on c.id = l.school_id and c.status = 'active'
  join book_copies k on k.id = l.copy_id join books b on b.id = k.book_id
  left join students s on s.id = l.student_id
  cross join lateral (
    select s.user_id union
    select g.user_id from student_guardians x join guardians g on g.id = x.guardian_id where x.student_id = l.student_id union
    select m.user_id from employees m where m.id = l.employee_id) u
  where l.returned_on is null and l.due_on < p_today and u.user_id is not null
  on conflict on constraint notified_once do nothing
$$;
revoke execute on function remind_loans(date) from public;
grant execute on function remind_loans(date) to app;

-- ---------------------------------------------------------------- Transport

create table routes (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  name         text not null check (name <> ''),
  vehicle      text not null default '',
  seats        int not null check (seats between 1 and 200),
  driver       text not null default '',
  driver_phone text not null default '' check (driver_phone ~ '^(\+91[6-9][0-9]{9})?$'),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id)
);
create unique index routes_name on routes (school_id, lower(name));

create table stops (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  route_id   uuid not null,
  position   int not null,
  name       text not null check (name <> ''),
  pickup     time,
  dropoff    time,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, route_id, id),
  foreign key (school_id, route_id) references routes (school_id, id) on delete cascade
);
create index on stops (route_id);

create table route_assignments (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  student_id uuid not null,
  route_id   uuid not null,
  stop_id    uuid, -- null once the stop has been removed
  started_on date not null,
  ended_on   date check (ended_on >= started_on),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  check (ended_on is not null or stop_id is not null),
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, route_id) references routes (school_id, id) on delete cascade,
  foreign key (school_id, route_id, stop_id) references stops (school_id, route_id, id) on delete set null (stop_id)
);
create unique index route_assignments_once on route_assignments (student_id) where ended_on is null;
create index on route_assignments (route_id);
create index on route_assignments (stop_id);

-- ---------------------------------------------------------------- Hostel

create table hostels (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  name         text not null check (name <> ''),
  kind         text not null check (kind in ('girls', 'boys', 'mixed')),
  warden       text not null default '',
  warden_phone text not null default '' check (warden_phone ~ '^(\+91[6-9][0-9]{9})?$'),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id)
);
create unique index hostels_name on hostels (school_id, lower(name));

create table rooms (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  hostel_id  uuid not null,
  name       text not null check (name <> ''),
  beds       int not null check (beds between 1 and 100),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, hostel_id) references hostels (school_id, id) on delete cascade
);
create unique index rooms_name on rooms (hostel_id, lower(name));

create table room_allocations (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  student_id uuid not null,
  room_id    uuid not null,
  started_on date not null,
  ended_on   date check (ended_on >= started_on),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, room_id) references rooms (school_id, id) on delete cascade
);
create unique index room_allocations_once on room_allocations (student_id) where ended_on is null;
create index on room_allocations (room_id);

-- A student who leaves the school gives up their bus seat and bed, whichever screen marks them as left.
-- +goose StatementBegin
create function free_places() returns trigger language plpgsql as $$
begin
  update route_assignments set ended_on = greatest(started_on, new.left_on), updated_at = now() where student_id = new.id and ended_on is null;
  update room_allocations set ended_on = greatest(started_on, new.left_on), updated_at = now() where student_id = new.id and ended_on is null;
  return null;
end $$;
-- +goose StatementEnd
create trigger free_places after update of left_on on students for each row when (old.left_on is null and new.left_on is not null) execute function free_places();

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['books', 'book_copies', 'loans', 'routes', 'stops', 'route_assignments', 'hostels', 'rooms', 'room_allocations'] loop
    execute format('alter table %I enable row level security', t);
    execute format('create policy tenant on %I to app_school using (school_id = current_school()) with check (school_id = current_school())', t);
    execute format('grant select, insert, update on %I to app_school', t);
    execute format('create trigger audit after insert or update or delete on %I for each row execute function audit_row()', t);
  end loop;
end $$;
-- +goose StatementEnd
-- Loans are never deleted, so a book that was ever lent stays.
grant delete on books, routes, stops, hostels, rooms to app_school;

-- +goose Down
drop trigger free_places on students;
drop function free_places(), remind_loans(date);
drop table room_allocations, rooms, hostels, route_assignments, stops, routes, loans, book_copies, books;
drop function current_section(uuid);
delete from counters where name = 'book';
alter table counters drop constraint counters_name_check, add constraint counters_name_check check (name in ('invoice', 'receipt', 'application'));
revoke update (library_days, library_limit) on schools from app_school;
alter table schools drop column library_days, drop column library_limit;
revoke update (duties, updated_at) on memberships from app_school;
alter table memberships drop column duties;
