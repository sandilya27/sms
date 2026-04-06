-- name: ListFees :many
select f.id, f.name, to_char(f.due_on, 'YYYY-MM-DD')::text as due_on, f.issued_at,
  count(b.id) filter (where i.voided_at is null) as invoices, coalesce(sum(b.billed), 0)::bigint as billed, coalesce(sum(b.waived), 0)::bigint as waived,
  coalesce(sum(b.paid - b.refunded), 0)::bigint as collected, coalesce(sum(greatest(b.balance, 0)), 0)::bigint as unpaid
from fee_structures f left join invoices i on i.structure_id = f.id left join invoice_balances b on b.id = i.id
where f.year_id = $1
group by f.id
order by f.due_on, f.created_at;

-- name: GetFee :one
select f.id, f.name, f.year_id, y.name as year, to_char(f.due_on, 'YYYY-MM-DD')::text as due_on, f.issued_at,
  (select count(*) from fee_waiting(f.id)) as waiting
from fee_structures f join academic_years y on y.id = f.year_id where f.id = $1;

-- name: LockFee :one
select id, name, issued_at from fee_structures where id = $1 for update;

-- name: ListFeeAmounts :many
select k.class_id, k.name, k.amount from fee_components k join classes c on c.id = k.class_id where k.structure_id = $1 order by c.position, c.name, k.position;

-- name: CreateFee :one
insert into fee_structures (school_id, year_id, name, due_on) values ($1, $2, $3, sqlc.arg(due_on)::text::date) returning id;

-- name: CopyFeeAmounts :exec
insert into fee_components (school_id, structure_id, class_id, position, name, amount)
select k.school_id, sqlc.arg(to_fee)::uuid, k.class_id, k.position, k.name, k.amount from fee_components k where k.structure_id = sqlc.arg(from_fee);

-- name: UpdateFee :execrows
update fee_structures set name = $2, due_on = sqlc.arg(due_on)::text::date, updated_at = now() where id = $1;

-- name: UpdateFeeInvoices :exec
-- Extending a due date reaches the invoices already sent.
update invoices set title = $2, due_on = sqlc.arg(due_on)::text::date, updated_at = now() where structure_id = $1 and voided_at is null;

-- name: DeleteFee :execrows
delete from fee_structures where id = $1;

-- name: DropFeeAmounts :exec
delete from fee_components where structure_id = $1 and class_id = $2;

-- name: SaveFeeAmount :exec
insert into fee_components (school_id, structure_id, class_id, position, name, amount) values ($1, $2, $3, $4, $5, $6);

-- name: CountFeeWaiting :one
select count(*) from fee_waiting($1);

-- name: TakeNumbers :one
-- Returns the last of n new numbers.
insert into counters (school_id, name, value) values ($1, $2, sqlc.arg(n)::bigint)
on conflict (school_id, name) do update set value = counters.value + excluded.value
returning value;

-- name: IssueInvoices :one
with made as (
  insert into invoices (school_id, number, student_id, structure_id, title, section, issued_on, due_on)
  select f.school_id, 'INV-' || lpad((sqlc.arg(first)::bigint + w.place - 1)::text, greatest(5, length((sqlc.arg(first)::bigint + w.place - 1)::text)), '0'),
    w.student_id, f.id, f.name, w.section, sqlc.arg(issued_on)::text::date, f.due_on
  from fee_structures f cross join fee_waiting(f.id) w
  where f.id = $1 and w.place <= sqlc.arg(n)::bigint
  returning id, student_id
), lines as (
  insert into invoice_lines (school_id, invoice_id, position, name, amount)
  select k.school_id, m.id, k.position, k.name, k.amount
  from made m join fee_waiting($1) w on w.student_id = m.student_id
  join fee_components k on k.structure_id = $1 and k.class_id = w.class_id
)
select count(*) from made;

-- name: SetFeeIssued :exec
update fee_structures set issued_at = case when sqlc.arg(issued)::boolean then coalesce(issued_at, now()) end, updated_at = now() where id = $1;

-- name: LockFeeInvoices :exec
select from invoices where structure_id = $1 and voided_at is null order by id for update;

-- name: CountFeePaid :one
select count(*) from invoices i join invoice_balances b on b.id = i.id where i.structure_id = $1 and i.voided_at is null and b.paid <> b.refunded;

-- name: VoidFeeInvoices :exec
update invoices set voided_at = now(), void_reason = $2, updated_at = now() where structure_id = $1 and voided_at is null;

-- name: WithdrawFeeNotices :exec
delete from notifications n using invoices i where i.structure_id = $1 and n.key = 'invoice:' || i.id;

-- name: NotifyInvoices :exec
-- Tells guardians about invoices that nobody has been told about: one fee's, or a single one.
insert into notifications (school_id, user_id, key, title, href)
select distinct i.school_id, g.user_id, 'invoice:' || i.id, i.title || ' for ' || s.name || ', due ' || to_char(i.due_on, 'FMDD Mon'), '/invoices/' || i.id
from invoices i join students s on s.id = i.student_id
join student_guardians l on l.student_id = s.id join guardians g on g.id = l.guardian_id
where (i.structure_id = sqlc.narg(fee_id) or i.id = sqlc.narg(invoice_id)) and i.voided_at is null and g.user_id is not null
on conflict on constraint notified_once do nothing;

-- name: ListInvoices :many
-- Numbers follow class order, so one fee's invoices read class by class.
select i.id, i.number, i.title, s.name as student, s.admission_no, i.section, to_char(i.due_on, 'YYYY-MM-DD')::text as due_on, i.voided_at, b.billed, b.waived, b.paid, b.refunded, b.balance, count(*) over () as total
from invoices i join invoice_balances b on b.id = i.id join students s on s.id = i.student_id
where (sqlc.narg(fee_id)::uuid is null or i.structure_id = sqlc.narg(fee_id))
  and (sqlc.arg(search)::text = '' or strpos(lower(s.name), lower(sqlc.arg(search))) > 0 or lower(sqlc.arg(search)) in (lower(s.admission_no), lower(i.number), lower(i.section)))
  and case sqlc.arg(state)::text when 'unpaid' then b.balance > 0 when 'paid' then b.balance = 0 and i.voided_at is null when 'overpaid' then b.balance < 0 when 'void' then i.voided_at is not null else true end
order by i.created_at desc, length(i.number), i.number
limit 50 offset sqlc.arg(skip)::int;

-- name: ListStudentInvoices :many
select i.id, i.number, i.title, to_char(i.due_on, 'YYYY-MM-DD')::text as due_on, i.voided_at, b.billed, b.waived, b.paid, b.refunded, b.balance
from invoices i join invoice_balances b on b.id = i.id
where i.student_id = $1 and can_see_student(i.student_id, sqlc.arg(scope)::int) and (sqlc.arg(scope)::int >= 3 or i.voided_at is null or b.balance <> 0)
order by i.due_on desc, i.created_at desc;

-- name: CurrentSection :one
-- The student's class this year, or the last one they were in.
select coalesce((
  select c.name || ' ' || x.name from enrollments e join academic_years y on y.id = e.year_id
  join sections x on x.id = e.section_id join classes c on c.id = x.class_id
  where e.student_id = $1 order by (current_date between y.starts_on and y.ends_on) desc, y.starts_on desc limit 1), '')::text;

-- name: CreateInvoice :one
insert into invoices (school_id, number, student_id, title, section, issued_on, due_on)
values ($1, $2, $3, $4, $5, sqlc.arg(issued_on)::text::date, sqlc.arg(due_on)::text::date) returning id;

-- name: CreateInvoiceLine :exec
insert into invoice_lines (school_id, invoice_id, position, name, amount) values ($1, $2, $3, $4, $5);

-- name: LockInvoice :exec
-- Taken before anything that changes a balance, so two payments at once can't both fit.
select from invoices where id = $1 for update;

-- name: GetInvoice :one
select i.id, i.number, i.student_id, s.name as student, s.admission_no, i.structure_id, i.title, i.section, to_char(i.issued_on, 'YYYY-MM-DD')::text as issued_on,
  to_char(i.due_on, 'YYYY-MM-DD')::text as due_on, i.voided_at, i.void_reason, b.billed, b.waived, b.paid, b.refunded, b.balance
from invoices i join invoice_balances b on b.id = i.id join students s on s.id = i.student_id
where i.id = $1 and can_see_student(i.student_id, sqlc.arg(scope)::int);

-- name: ListInvoiceLines :many
select name, amount from invoice_lines where invoice_id = $1 order by position;

-- name: VoidInvoice :exec
update invoices set voided_at = now(), void_reason = $2, updated_at = now() where id = $1;

-- name: ListWaivers :many
select w.id, w.amount, w.reason, w.status, coalesce(u.name, '')::text as requested_by, coalesce(d.name, '')::text as decided_by, w.created_at
from waivers w left join users u on u.id = w.requested_by left join users d on d.id = w.decided_by
where w.invoice_id = $1 order by w.created_at;

-- name: ListPendingWaivers :many
select w.id, w.amount, w.reason, coalesce(u.name, '')::text as requested_by, w.created_at, i.id as invoice_id, i.number, i.title, i.section, s.name as student, b.balance,
  (w.requested_by is distinct from current_app_user() and not exists (
    select from student_guardians l join guardians g on g.id = l.guardian_id where l.student_id = i.student_id and g.user_id = current_app_user()))::boolean as yours
from waivers w join invoices i on i.id = w.invoice_id join invoice_balances b on b.id = i.id join students s on s.id = i.student_id left join users u on u.id = w.requested_by
where w.status = 'pending' and i.voided_at is null order by w.created_at;

-- name: CreateWaiver :one
insert into waivers (school_id, invoice_id, amount, reason, requested_by) values ($1, $2, $3, $4, current_app_user()) returning id;

-- name: GetWaiver :one
-- yours: neither asked for by this person nor for their own child.
select w.id, w.invoice_id, w.amount, w.status, (w.requested_by is distinct from current_app_user() and not exists (
    select from student_guardians l join guardians g on g.id = l.guardian_id where l.student_id = i.student_id and g.user_id = current_app_user()))::boolean as yours
from waivers w join invoices i on i.id = w.invoice_id where w.id = $1;

-- name: DecideWaiver :exec
update waivers set status = $2, decided_by = current_app_user(), decided_at = now(), updated_at = now() where id = $1;

-- name: NotifyWaiver :exec
insert into notifications (school_id, user_id, key, title, href)
select distinct w.school_id, m.user_id, 'waiver:' || w.id, 'A concession for ' || s.name || ' needs a decision', '/fees/concessions'
from waivers w join invoices i on i.id = w.invoice_id join students s on s.id = i.student_id join memberships m on m.school_id = w.school_id and m.role = 'school_admin'
where w.id = $1 and m.user_id is distinct from w.requested_by
on conflict on constraint notified_once do nothing;

-- name: FindPayment :one
select id from payments where request_id = $1;

-- name: CreatePayment :one
insert into payments (school_id, invoice_id, request_id, number, amount, method, reference, received_on, receipt, recorded_by)
values ($1, $2, $3, $4, $5, $6, $7, sqlc.arg(received_on)::text::date, $8, current_app_user()) returning id;

-- name: UserName :one
select coalesce((select u.name from users u where u.id = current_app_user()), '')::text;

-- name: ListPayments :many
select p.id, p.number, p.amount, p.method, p.reference, to_char(p.received_on, 'YYYY-MM-DD')::text as received_on, coalesce(u.name, '')::text as recorded_by
from payments p left join users u on u.id = p.recorded_by where p.invoice_id = $1 order by p.received_on, p.created_at;

-- name: ListRefunds :many
select r.id, r.payment_id, r.amount, r.method, r.reason, to_char(r.refunded_on, 'YYYY-MM-DD')::text as refunded_on, coalesce(u.name, '')::text as recorded_by
from refunds r join payments p on p.id = r.payment_id left join users u on u.id = r.recorded_by where p.invoice_id = $1 order by r.refunded_on, r.created_at;

-- name: GetPayment :one
select p.id, p.invoice_id, p.number, p.amount, p.method, p.receipt, to_char(p.received_on, 'YYYY-MM-DD')::text as received_on,
  coalesce((select sum(r.amount) from refunds r where r.payment_id = p.id), 0)::bigint as refunded
from payments p join invoices i on i.id = p.invoice_id
where p.id = $1 and can_see_student(i.student_id, sqlc.arg(scope)::int);

-- name: CreateRefund :exec
insert into refunds (school_id, payment_id, request_id, amount, method, reason, refunded_on, recorded_by)
values ($1, $2, $3, $4, $5, $6, sqlc.arg(refunded_on)::text::date, current_app_user());

-- name: RefundSaved :one
select exists (select from refunds where request_id = $1)::boolean;

-- name: NotifyPayment :exec
insert into notifications (school_id, user_id, key, title, href)
select distinct p.school_id, g.user_id, 'payment:' || p.id, 'Payment received for ' || s.name || ', receipt ' || p.number, '/invoices/' || i.id
from payments p join invoices i on i.id = p.invoice_id join students s on s.id = i.student_id
join student_guardians l on l.student_id = s.id join guardians g on g.id = l.guardian_id
where p.id = $1 and g.user_id is not null
on conflict on constraint notified_once do nothing;

-- name: ListUnpaid :many
-- Everyone with something past its due date, most owed first. People who have left still owe it.
select s.id as student_id, s.name, s.admission_no, (s.left_on is not null)::boolean as has_left, coalesce(cl.section, '')::text as section, coalesce(gu.name, '')::text as guardian, coalesce(gu.phone, '')::text as phone,
  o.amount, o.invoices, o.oldest
from (
  select i.student_id, sum(b.balance)::bigint as amount, count(*) as invoices, to_char(min(i.due_on), 'YYYY-MM-DD')::text as oldest
  from invoices i join invoice_balances b on b.id = i.id
  where i.voided_at is null and i.due_on < sqlc.arg(today)::text::date and b.balance > 0
  group by i.student_id) o
join students s on s.id = o.student_id
left join (
  select distinct on (e.student_id) e.student_id, x.class_id, c.name || ' ' || x.name as section
  from enrollments e join academic_years y on y.id = e.year_id join sections x on x.id = e.section_id join classes c on c.id = x.class_id
  order by e.student_id, (sqlc.arg(today)::text::date between y.starts_on and y.ends_on) desc, y.starts_on desc) cl on cl.student_id = s.id
left join (
  select distinct on (l.student_id) l.student_id, g.name, g.phone from student_guardians l join guardians g on g.id = l.guardian_id order by l.student_id, l.created_at, g.name) gu on gu.student_id = s.id
where sqlc.narg(class_id)::uuid is null or cl.class_id = sqlc.narg(class_id)
order by o.amount desc, s.name;

-- name: ListCollections :many
-- Payments and refunds in the order an accountant checks them against the bank. Refunds are below zero.
select p.id as payment_id, i.id as invoice_id, to_char(t.date, 'YYYY-MM-DD')::text as date, t.kind, p.number, i.number as invoice, i.title, s.name as student, s.admission_no, i.section, t.method, t.detail, t.amount
from (
  select id as payment_id, received_on as date, 'payment'::text as kind, method, reference as detail, amount, created_at from payments
  union all
  select payment_id, refunded_on, 'refund', method, reason, -amount, created_at from refunds) t
join payments p on p.id = t.payment_id join invoices i on i.id = p.invoice_id join students s on s.id = i.student_id
where t.date between sqlc.arg(from_date)::text::date and sqlc.arg(to_date)::text::date
order by t.date, t.created_at;

-- name: CreateAttempt :one
insert into payment_attempts (school_id, invoice_id, amount, provider, created_by) values ($1, $2, $3, $4, current_app_user()) returning id;

-- name: OpenAttempt :one
-- A page for the same amount that can still be used for a few minutes.
select page_url from payment_attempts
where invoice_id = $1 and amount = $2 and provider = $3 and status = 'created' and page_url <> '' and expires_at > now() + interval '5 minutes'
order by expires_at desc limit 1;

-- name: SetAttemptPage :exec
update payment_attempts set gateway_id = $2, page_url = $3, expires_at = $4, updated_at = now() where id = $1;

-- name: OpenPayments :many
select school_id::uuid, attempt_id::uuid, gateway_id::text from open_payments();

-- name: GetPaymentAccount :one
select key_id, key_secret, webhook_secret, enabled from payment_accounts where school_id = $1;

-- name: SavePaymentAccount :exec
insert into payment_accounts (school_id, key_id, key_secret, webhook_secret) values ($1, $2, $3, $4)
on conflict (school_id) do update set key_id = excluded.key_id, key_secret = excluded.key_secret, webhook_secret = excluded.webhook_secret, enabled = true, updated_at = now();

-- name: EnablePaymentAccount :execrows
update payment_accounts set enabled = $2, updated_at = now() where school_id = $1;

-- name: LockAttempt :one
select id, invoice_id, amount, provider, status from payment_attempts where id = $1 for update;

-- name: SaveEvent :execrows
insert into payment_events (school_id, provider, event_id, attempt_id, status) values ($1, $2, $3, $4, $5) on conflict on constraint payment_events_once do nothing;

-- name: SetAttempt :exec
update payment_attempts set status = $2, updated_at = now() where id = $1;

-- name: RemindOverdue :exec
select remind_overdue(sqlc.arg(today)::text::date);
