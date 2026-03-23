-- +goose Up

-- ---------------------------------------------------------------- Admissions

-- The year families can apply for on the school's own page. Null: closed.
alter table schools
  add column admissions_year_id uuid,
  add foreign key (id, admissions_year_id) references academic_years (school_id, id);
grant update (admissions_year_id) on schools to app_school;

alter table counters drop constraint counters_name_check, add constraint counters_name_check check (name in ('invoice', 'receipt', 'application'));

create table admission_applications (
  id              uuid primary key default gen_random_uuid(),
  school_id       uuid not null references schools,
  number          text not null,
  year_id         uuid not null,
  class_id        uuid not null,
  name            text not null check (name <> ''),
  date_of_birth   date not null,
  gender          text not null check (gender in ('female', 'male', 'other')),
  address         text not null default '',
  previous_school text not null default '',
  guardian        text not null check (guardian <> ''),
  relation        text not null check (relation in ('mother', 'father', 'guardian')),
  phone           text not null check (phone ~ '^\+91[6-9][0-9]{9}$'),
  email           text not null default '' check (email = lower(email)),
  online          boolean not null, -- sent by the family, who agreed to the school keeping these details
  status          text not null default 'new' check (status in ('new', 'review', 'interview', 'waitlist', 'offered', 'enrolled', 'rejected', 'withdrawn')),
  interview_at    timestamptz,
  offer_until     date,
  student_id      uuid,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now(),
  unique (school_id, id),
  constraint admission_applications_number unique (school_id, number),
  check ((status = 'enrolled') = (student_id is not null)),
  foreign key (school_id, year_id) references academic_years (school_id, id),
  foreign key (school_id, class_id) references classes (school_id, id),
  foreign key (school_id, student_id) references students (school_id, id)
);
-- One open application for each child, so pressing the button twice makes one.
create unique index admission_applications_once on admission_applications (school_id, year_id, phone, date_of_birth, lower(name)) where status not in ('rejected', 'withdrawn');
create index on admission_applications (school_id, year_id, status);

-- Everything that has happened to an application. The message goes to the family; the note stays in the school.
create table admission_events (
  id             uuid primary key default gen_random_uuid(),
  school_id      uuid not null references schools,
  application_id uuid not null,
  status         text not null,
  message        text not null default '',
  note           text not null default '',
  created_by     uuid references users, -- null: the family
  created_at     timestamptz not null default clock_timestamp(),
  unique (school_id, id),
  foreign key (school_id, application_id) references admission_applications (school_id, id)
);
create index on admission_events (application_id, created_at);

-- Lets the public form find its school. Everything after that runs inside that school.
create function find_school_id(p_code text) returns uuid language sql stable security definer set search_path = public, pg_temp as $$
  select id from schools where code = lower(p_code) and status = 'active'
$$;
revoke execute on function find_school_id(text) from public;
grant execute on function find_school_id(text) to app;

-- ---------------------------------------------------------------- Payroll
-- Money is whole paise. A payslip is worked out from the salary until the month is approved, then it is closed.

-- What someone earns from a month onwards. A raise is a new row, so old months keep their own.
create table salary_structures (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  employee_id uuid not null,
  starts_on   date not null check (extract(day from starts_on) = 1),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (school_id, id),
  constraint salary_structures_once unique (school_id, employee_id, starts_on),
  foreign key (school_id, employee_id) references employees (school_id, id)
);

create table salary_components (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  structure_id uuid not null,
  position     int not null,
  kind         text not null check (kind in ('earning', 'deduction')),
  name         text not null check (name <> ''),
  amount       bigint not null check (amount between 1 and 1000000000),
  created_at   timestamptz not null default now(),
  unique (school_id, structure_id, position),
  foreign key (school_id, structure_id) references salary_structures (school_id, id) on delete cascade
);

create table payroll_runs (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  month        date not null check (extract(day from month) = 1),
  status       text not null default 'draft' check (status in ('draft', 'submitted', 'approved')),
  note         text not null default '', -- why it was sent back
  submitted_by uuid references users,
  approved_by  uuid references users,
  approved_at  timestamptz,
  paid_on      date,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id),
  constraint payroll_runs_month unique (school_id, month),
  check (status <> 'approved' or approved_by <> submitted_by), -- two people, always
  check ((status = 'approved') = (approved_by is not null)),
  check (paid_on is null or status = 'approved')
);

create table payslips (
  id             uuid primary key default gen_random_uuid(),
  school_id      uuid not null references schools,
  run_id         uuid not null,
  employee_id    uuid not null,
  unpaid_days    numeric(3,1) not null default 0 check (unpaid_days >= 0 and unpaid_days * 2 = trunc(unpaid_days * 2)),
  days_by_hand   boolean not null default false, -- the office typed the days, so attendance no longer changes them
  slip           jsonb, -- what the person was given, copied on approval
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now(),
  unique (school_id, id),
  constraint payslips_once unique (school_id, run_id, employee_id),
  foreign key (school_id, run_id) references payroll_runs (school_id, id) on delete cascade,
  foreign key (school_id, employee_id) references employees (school_id, id)
);
create index on payslips (employee_id);

create table payslip_lines (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  payslip_id uuid not null,
  position   int not null,
  kind       text not null check (kind in ('earning', 'deduction')),
  name       text not null check (name <> ''),
  amount     bigint not null check (amount between 0 and 1000000000),
  extra      boolean not null, -- added for this month only, such as a bonus
  created_at timestamptz not null default now(),
  foreign key (school_id, payslip_id) references payslips (school_id, id) on delete cascade
);
create index on payslip_lines (payslip_id);

-- An approved month can't change, whatever the application does.
-- +goose StatementBegin
create function payroll_closed() returns trigger language plpgsql as $$
declare r jsonb := to_jsonb(coalesce(old, new)); closed boolean;
begin
  if tg_table_name = 'payroll_runs' then closed := r ->> 'status' <> 'draft';
  elsif tg_table_name = 'payslips' then closed := exists (select from payroll_runs where id = (r ->> 'run_id')::uuid and status = 'approved');
  else closed := exists (select from payroll_runs p join payslips s on s.run_id = p.id where s.id = (r ->> 'payslip_id')::uuid and p.status = 'approved');
  end if;
  if closed then raise exception 'this payroll month is closed'; end if;
  return case when tg_op = 'DELETE' then old else new end;
end $$;
-- +goose StatementEnd
create trigger closed before delete on payroll_runs for each row execute function payroll_closed();
create trigger closed before insert or update or delete on payslips for each row execute function payroll_closed();
create trigger closed before insert or update or delete on payslip_lines for each row execute function payroll_closed();

-- The only place take-home pay is worked out.
create view payslip_totals with (security_invoker = true) as
  select s.id, s.school_id, t.earned, t.deducted, (t.earned - t.deducted)::bigint as net
  from payslips s cross join lateral (
    select coalesce(sum(l.amount) filter (where l.kind = 'earning'), 0)::bigint as earned, coalesce(sum(l.amount) filter (where l.kind = 'deduction'), 0)::bigint as deducted
    from payslip_lines l where l.payslip_id = s.id) t;

-- Who should be paid for a month, by which salary, and the days they aren't paid for: before
-- joining, after leaving, and absences that no approved leave covers.
create function payroll_due(p_month date) returns table (employee_id uuid, structure_id uuid, unpaid numeric) language sql stable as $$
  select m.id, s.id, greatest(0, m.joined_on - p_month) + greatest(0, z.last - coalesce(m.left_on, z.last)) + coalesce((
    select sum(case a.status when 'absent' then 1 else 0.5 end) from staff_attendance a
    where a.employee_id = m.id and a.status in ('absent', 'half_day') and a.date between greatest(p_month, m.joined_on) and least(z.last, m.left_on)
      and not exists (select from leave_requests l where l.employee_id = m.id and l.status = 'approved' and a.date between l.from_date and l.to_date)), 0)
  from employees m
  cross join lateral (select (p_month + interval '1 month')::date - 1 as last) z
  cross join lateral (select k.id from salary_structures k where k.employee_id = m.id and k.starts_on <= p_month order by k.starts_on desc limit 1) s
  where m.joined_on <= z.last and (m.left_on is null or m.left_on >= p_month)
$$;

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['admission_applications', 'admission_events', 'salary_structures', 'salary_components', 'payroll_runs', 'payslips', 'payslip_lines'] loop
    execute format('alter table %I enable row level security', t);
    execute format('create policy tenant on %I to app_school using (school_id = current_school()) with check (school_id = current_school())', t);
    execute format('grant select, insert on %I to app_school', t);
    if t <> 'payslip_lines' then
      execute format('create trigger audit after insert or update or delete on %I for each row execute function audit_row(%s)', t,
        case t when 'payslips' then '''slip''' else '' end);
    end if;
  end loop;
end $$;
-- +goose StatementEnd
-- Lines that come from the salary are rebuilt often, and the salary is already in the log.
create trigger audit after insert on payslip_lines for each row when (new.extra) execute function audit_row();
create trigger audit_removed after delete on payslip_lines for each row when (old.extra) execute function audit_row();

grant select on payslip_totals to app_school;
grant update (class_id, name, date_of_birth, gender, address, previous_school, guardian, relation, phone, email, status, interview_at, offer_until, student_id, updated_at) on admission_applications to app_school;
grant update (updated_at) on salary_structures to app_school;
grant delete on salary_components, payroll_runs, payslips, payslip_lines to app_school;
grant update (status, note, submitted_by, approved_by, approved_at, paid_on, updated_at) on payroll_runs to app_school;
grant update (unpaid_days, days_by_hand, slip, updated_at) on payslips to app_school;

-- +goose Down
drop view payslip_totals;
drop table payslip_lines, payslips, payroll_runs, salary_components, salary_structures, admission_events, admission_applications;
drop function payroll_due(date), payroll_closed(), find_school_id(text);
delete from counters where name = 'application';
alter table counters drop constraint counters_name_check, add constraint counters_name_check check (name in ('invoice', 'receipt'));
alter table schools drop column admissions_year_id;
