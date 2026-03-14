-- +goose Up
-- All money is whole paise. Invoices, payments and refunds are never deleted, and an amount
-- never changes once saved: mistakes are corrected with a void or a refund that gives a reason.

-- The last number used. Updating the row makes others wait, so numbers never repeat.
create table counters (
  school_id uuid not null references schools,
  name      text not null check (name in ('invoice', 'receipt')),
  value     bigint not null check (value > 0),
  primary key (school_id, name)
);

-- Something a year's families are asked to pay, such as "Quarter 1 fees".
create table fee_structures (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  year_id    uuid not null,
  name       text not null check (name <> ''),
  due_on     date not null,
  issued_at  timestamptz, -- while set, the amounts are closed
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, year_id) references academic_years (school_id, id)
);
create unique index fee_structures_name on fee_structures (school_id, year_id, lower(name));

create table fee_components (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  structure_id uuid not null,
  class_id     uuid not null,
  position     int not null,
  name         text not null check (name <> ''),
  amount       bigint not null check (amount between 1 and 1000000000),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id),
  unique (school_id, structure_id, class_id, position),
  foreign key (school_id, structure_id) references fee_structures (school_id, id) on delete cascade,
  foreign key (school_id, class_id) references classes (school_id, id)
);

create table invoices (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  number       text not null,
  student_id   uuid not null,
  structure_id uuid, -- null: a charge for one student
  title        text not null check (title <> ''),
  section      text not null, -- as it was when issued
  issued_on    date not null,
  due_on       date not null,
  voided_at    timestamptz,
  void_reason  text not null default '',
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id),
  constraint invoices_number unique (school_id, number),
  check ((voided_at is null) = (void_reason = '')),
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, structure_id) references fee_structures (school_id, id)
);
create unique index invoices_once on invoices (school_id, structure_id, student_id) where voided_at is null;
create index on invoices (student_id);

create table invoice_lines (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  invoice_id uuid not null,
  position   int not null,
  name       text not null check (name <> ''),
  amount     bigint not null check (amount between 1 and 1000000000),
  created_at timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, invoice_id) references invoices (school_id, id)
);
create index on invoice_lines (invoice_id);

-- Money the school agrees not to collect. Only approved ones count.
create table waivers (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  invoice_id   uuid not null,
  amount       bigint not null check (amount > 0),
  reason       text not null check (reason <> ''),
  status       text not null default 'pending' check (status in ('pending', 'approved', 'rejected')),
  requested_by uuid references users,
  decided_by   uuid references users,
  decided_at   timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, invoice_id) references invoices (school_id, id)
);
create index on waivers (invoice_id);
create index on waivers (school_id) where status = 'pending';

-- One try at paying online. The amount is set here, never by the browser.
create table payment_attempts (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  invoice_id uuid not null,
  amount     bigint not null check (amount > 0),
  provider   text not null,
  status     text not null default 'created' check (status in ('created', 'paid', 'failed', 'cancelled')),
  created_by uuid references users,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, invoice_id) references invoices (school_id, id)
);

-- Every message a payment gateway has sent, so a repeated one does nothing.
create table payment_events (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  provider   text not null,
  event_id   text not null,
  attempt_id uuid not null,
  status     text not null,
  created_at timestamptz not null default now(),
  unique (school_id, id),
  constraint payment_events_once unique (provider, event_id),
  foreign key (school_id, attempt_id) references payment_attempts (school_id, id)
);

create table payments (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  invoice_id  uuid not null,
  request_id  uuid not null, -- made by the form, or the attempt for an online payment: sending it twice saves it once
  number      text not null,
  amount      bigint not null check (amount > 0),
  method      text not null check (method in ('cash', 'upi', 'card', 'cheque', 'bank_transfer', 'online')),
  reference   text not null check (method = 'cash' or reference <> ''),
  received_on date not null,
  receipt     jsonb not null, -- what the family was given
  recorded_by uuid references users, -- null: the payment gateway
  created_at  timestamptz not null default now(),
  unique (school_id, id),
  constraint payments_number unique (school_id, number),
  constraint payments_once unique (school_id, request_id),
  foreign key (school_id, invoice_id) references invoices (school_id, id)
);
create index on payments (invoice_id);
create index on payments (school_id, received_on);

-- Money given back, or a payment that never arrived, such as a returned cheque.
create table refunds (
  id          uuid primary key default gen_random_uuid(),
  school_id   uuid not null references schools,
  payment_id  uuid not null,
  request_id  uuid not null,
  amount      bigint not null check (amount > 0),
  method      text not null check (method in ('cash', 'upi', 'card', 'cheque', 'bank_transfer', 'online')),
  reason      text not null check (reason <> ''),
  refunded_on date not null,
  recorded_by uuid references users,
  created_at  timestamptz not null default now(),
  unique (school_id, id),
  constraint refunds_once unique (school_id, request_id),
  foreign key (school_id, payment_id) references payments (school_id, id)
);
create index on refunds (payment_id);
create index on refunds (school_id, refunded_on);

-- The only place a balance is worked out. Below zero means the family has paid too much.
-- security_invoker keeps the reader inside their own school.
create view invoice_balances with (security_invoker = true) as
  select i.id, i.school_id, m.billed, m.waived, m.paid, m.refunded, (m.billed - m.waived - m.paid + m.refunded)::bigint as balance
  from invoices i cross join lateral (
    select
      case when i.voided_at is null then coalesce((select sum(l.amount) from invoice_lines l where l.invoice_id = i.id), 0) else 0 end::bigint as billed,
      case when i.voided_at is null then coalesce((select sum(w.amount) from waivers w where w.invoice_id = i.id and w.status = 'approved'), 0) else 0 end::bigint as waived,
      coalesce((select sum(p.amount) from payments p where p.invoice_id = i.id), 0)::bigint as paid,
      coalesce((select sum(r.amount) from refunds r join payments p on p.id = r.payment_id where p.invoice_id = i.id), 0)::bigint as refunded) m;

-- Students who should have an invoice for a fee and don't. One voided on purpose isn't made
-- again, unless the whole fee was withdrawn, which clears issued_at.
create function fee_waiting(p_structure uuid) returns table (student_id uuid, class_id uuid, section text, place bigint) language sql stable as $$
  select s.id, c.id, c.name || ' ' || x.name, row_number() over (order by c.position, c.name, x.name, s.name, s.id)
  from fee_structures f
  join sections x on x.year_id = f.year_id
  join classes c on c.id = x.class_id
  join enrollments e on e.section_id = x.id
  join students s on s.id = e.student_id and s.left_on is null
  where f.id = p_structure and exists (select from fee_components k where k.structure_id = f.id and k.class_id = c.id)
    and not exists (select from invoices i where i.structure_id = f.id and i.student_id = s.id and (i.voided_at is null or i.voided_at >= f.issued_at))
$$;

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['counters', 'fee_structures', 'fee_components', 'invoices', 'invoice_lines', 'waivers', 'payment_attempts', 'payment_events', 'payments', 'refunds'] loop
    execute format('alter table %I enable row level security', t);
    execute format('create policy tenant on %I to app_school using (school_id = current_school()) with check (school_id = current_school())', t);
    execute format('grant select, insert on %I to app_school', t);
    if t <> 'counters' then
      execute format('create trigger audit after insert or update or delete on %I for each row execute function audit_row(%s)', t,
        case t when 'payments' then '''receipt''' else '' end);
    end if;
  end loop;
end $$;
-- +goose StatementEnd
grant select on invoice_balances to app_school;
-- Lines, payments, refunds and events can only be added.
grant update (value) on counters to app_school;
grant update, delete on fee_structures, fee_components to app_school;
grant update (title, due_on, voided_at, void_reason, updated_at) on invoices to app_school;
grant update (status, decided_by, decided_at, updated_at) on waivers to app_school;
grant update (status, updated_at) on payment_attempts to app_school;

-- Tells guardians in every school about unpaid invoices past their due date, once a month each.
create function remind_overdue(p_today date) returns void
language sql security definer set search_path = public, pg_temp as $$
  insert into notifications (school_id, user_id, key, title, href)
  select distinct i.school_id, g.user_id, 'overdue:' || i.id || ':' || to_char(p_today, 'YYYY-MM'),
    i.title || ' for ' || s.name || ' was due on ' || to_char(i.due_on, 'FMDD Mon'), '/invoices/' || i.id
  from invoices i join schools c on c.id = i.school_id and c.status = 'active'
  join invoice_balances b on b.id = i.id join students s on s.id = i.student_id
  join student_guardians l on l.student_id = s.id join guardians g on g.id = l.guardian_id
  where i.voided_at is null and i.due_on < p_today and b.balance > 0 and g.user_id is not null
  on conflict on constraint notified_once do nothing
$$;
revoke execute on function remind_overdue(date) from public;
grant execute on function remind_overdue(date) to app;

-- +goose Down
drop function remind_overdue(date), fee_waiting(uuid);
drop view invoice_balances;
drop table refunds, payments, payment_events, payment_attempts, waivers, invoice_lines, invoices, fee_components, fee_structures, counters;
