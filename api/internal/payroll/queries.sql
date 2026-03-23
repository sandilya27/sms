-- name: ListSalaries :many
-- Everyone at the school now, with what they earn in a full month.
select m.id, m.name, m.employee_no, m.job_title, coalesce(to_char(s.starts_on, 'YYYY-MM'), '')::text as since, coalesce(t.earned, 0)::bigint as earned, coalesce(t.deducted, 0)::bigint as deducted
from employees m
left join lateral (select k.id, k.starts_on from salary_structures k where k.employee_id = m.id and k.starts_on <= sqlc.arg(today)::text::date order by k.starts_on desc limit 1) s on true
left join lateral (select sum(c.amount) filter (where c.kind = 'earning') as earned, sum(c.amount) filter (where c.kind = 'deduction') as deducted from salary_components c where c.structure_id = s.id) t on true
where m.left_on is null order by m.name, m.id;

-- name: ListSalaryHistory :many
select to_char(s.starts_on, 'YYYY-MM')::text as since, c.kind, c.name, c.amount
from salary_structures s join salary_components c on c.structure_id = s.id where s.employee_id = $1 order by s.starts_on desc, c.position;

-- name: SaveSalary :one
insert into salary_structures (school_id, employee_id, starts_on) values ($1, $2, sqlc.arg(starts_on)::text::date)
on conflict on constraint salary_structures_once do update set updated_at = now() returning id;

-- name: DropSalaryLines :exec
delete from salary_components where structure_id = $1;

-- name: SaveSalaryLine :exec
insert into salary_components (school_id, structure_id, position, kind, name, amount) values ($1, $2, $3, $4, $5, $6);

-- name: IsMyRecord :one
select (user_id is not distinct from current_app_user())::boolean from employees where id = $1;

-- name: ListRuns :many
select r.id, to_char(r.month, 'YYYY-MM')::text as month, r.status, coalesce(to_char(r.paid_on, 'YYYY-MM-DD'), '')::text as paid_on, count(t.id) as people,
  coalesce(sum(t.earned), 0)::bigint as earned, coalesce(sum(t.deducted), 0)::bigint as deducted, coalesce(sum(t.net), 0)::bigint as net,
  (r.submitted_by is not distinct from current_app_user())::boolean as submitted_by_me
from payroll_runs r left join payslips s on s.run_id = r.id left join payslip_totals t on t.id = s.id
group by r.id order by r.month desc;

-- name: ListOpenRuns :many
select id from payroll_runs where status = 'draft' and month >= sqlc.arg(month)::text::date order by id for update;

-- name: CreateRun :one
insert into payroll_runs (school_id, month) values ($1, sqlc.arg(month)::text::date) returning id;

-- name: LockRun :one
select id, to_char(month, 'YYYY-MM')::text as month, status, submitted_by, coalesce(to_char(paid_on, 'YYYY-MM-DD'), '')::text as paid_on from payroll_runs where id = $1 for update;

-- name: GetRun :one
select r.id, to_char(r.month, 'YYYY-MM')::text as month, extract(day from r.month + interval '1 month' - interval '1 day')::int as days, r.status, r.note, coalesce(u.name, '')::text as submitted_by, coalesce(a.name, '')::text as approved_by, r.approved_at,
  coalesce(to_char(r.paid_on, 'YYYY-MM-DD'), '')::text as paid_on, (r.submitted_by is not distinct from current_app_user())::boolean as submitted_by_me
from payroll_runs r left join users u on u.id = r.submitted_by left join users a on a.id = r.approved_by where r.id = $1;

-- name: DeleteRun :execrows
delete from payroll_runs where id = $1 and status = 'draft';

-- name: DropPayslips :exec
-- People whose salary or dates changed, so they are no longer due.
delete from payslips p using payroll_runs r where r.id = $1 and p.run_id = r.id and not exists (select from payroll_due(r.month) d where d.employee_id = p.employee_id);

-- name: AddPayslips :exec
insert into payslips (school_id, run_id, employee_id) select r.school_id, r.id, d.employee_id from payroll_runs r cross join payroll_due(r.month) d where r.id = $1
on conflict on constraint payslips_once do nothing;

-- name: CountUnpaidDays :exec
update payslips p set unpaid_days = d.unpaid, updated_at = now() from payroll_runs r cross join payroll_due(r.month) d
where r.id = $1 and p.run_id = r.id and d.employee_id = p.employee_id and not p.days_by_hand and p.unpaid_days <> d.unpaid;

-- name: DropSalaryPayLines :exec
delete from payslip_lines l using payslips p where p.id = l.payslip_id and p.run_id = $1 and not l.extra;

-- name: AddSalaryPayLines :exec
-- Earnings shrink with unpaid days, to the nearest rupee. Deductions stay as the office set them.
insert into payslip_lines (school_id, payslip_id, position, kind, name, amount, extra)
select p.school_id, p.id, c.position, c.kind, c.name, case when c.kind = 'deduction' or p.unpaid_days = 0 then c.amount else (round(c.amount * (z.days - p.unpaid_days) / z.days / 100) * 100)::bigint end, false
from payroll_runs r
cross join lateral (select extract(day from r.month + interval '1 month' - interval '1 day') as days) z
cross join payroll_due(r.month) d
join payslips p on p.run_id = r.id and p.employee_id = d.employee_id
join salary_components c on c.structure_id = d.structure_id
where r.id = $1;

-- name: ListPayslips :many
-- With last month's take-home pay beside it, so a mistake stands out.
select p.id, m.id as employee_id, m.name, m.employee_no, m.job_title, p.unpaid_days::float8 as unpaid_days, t.earned, t.deducted, t.net,
  coalesce((select o.net from payslips q join payroll_runs b on b.id = q.run_id join payslip_totals o on o.id = q.id where q.employee_id = m.id and b.month = r.month - interval '1 month'), 0)::bigint as before,
  exists (select from payslip_lines l where l.payslip_id = p.id and l.extra)::boolean as has_extras
from payslips p join payroll_runs r on r.id = p.run_id join employees m on m.id = p.employee_id join payslip_totals t on t.id = p.id
where p.run_id = $1 order by m.name, m.id;

-- name: ListWithoutSalary :many
-- People who worked in the month but have no salary set, so no payslip.
select m.id, m.name from employees m join payroll_runs r on r.id = $1
where m.joined_on < r.month + interval '1 month' and (m.left_on is null or m.left_on >= r.month) and not exists (select from payroll_due(r.month) d where d.employee_id = m.id)
order by m.name;

-- name: GetPayslip :one
select p.id, p.run_id, p.employee_id, r.status, to_char(r.month, 'YYYY-MM')::text as month, extract(day from r.month + interval '1 month' - interval '1 day')::int as days, coalesce(to_char(r.paid_on, 'YYYY-MM-DD'), '')::text as paid_on,
  m.name, m.employee_no, m.job_title, p.unpaid_days::float8 as unpaid_days, p.days_by_hand, p.slip, t.earned, t.deducted, t.net, (m.user_id is not distinct from current_app_user())::boolean as mine
from payslips p join payroll_runs r on r.id = p.run_id join employees m on m.id = p.employee_id join payslip_totals t on t.id = p.id
where p.id = $1 and (sqlc.arg(scope)::int >= 3 or m.user_id = current_app_user() and r.status = 'approved');

-- name: ListPayslipLines :many
select kind, name, amount, extra from payslip_lines where payslip_id = $1 order by extra, position;

-- name: SetUnpaidDays :exec
update payslips set unpaid_days = sqlc.arg(days)::float8::numeric, days_by_hand = true, updated_at = now() where id = $1;

-- name: UseAttendanceDays :exec
update payslips set days_by_hand = false, updated_at = now() where id = $1;

-- name: DropExtras :exec
delete from payslip_lines where payslip_id = $1 and extra;

-- name: AddExtra :exec
insert into payslip_lines (school_id, payslip_id, position, kind, name, amount, extra) values ($1, $2, $3, $4, $5, $6, true);

-- name: SetRunStatus :exec
update payroll_runs set status = $2, note = $3, submitted_by = case $2 when 'submitted' then current_app_user() when 'approved' then submitted_by end,
  approved_by = case $2 when 'approved' then current_app_user() end, approved_at = case $2 when 'approved' then now() end, updated_at = now()
where id = $1;

-- name: SetSlip :exec
update payslips set slip = sqlc.narg(slip), updated_at = now() where id = $1;

-- name: SetRunPaid :exec
update payroll_runs set paid_on = sqlc.arg(paid_on)::text::date, updated_at = now() where id = $1;

-- name: ListSlips :many
select p.slip from payslips p join employees m on m.id = p.employee_id where p.run_id = $1 and p.slip is not null order by m.name, m.id;

-- name: ListMyPayslips :many
-- One person's approved payslips: the caller's own, or anyone's for those who run payroll.
select p.id, to_char(r.month, 'YYYY-MM')::text as month, coalesce(to_char(r.paid_on, 'YYYY-MM-DD'), '')::text as paid_on, t.earned, t.deducted, t.net
from payslips p join payroll_runs r on r.id = p.run_id join employees m on m.id = p.employee_id join payslip_totals t on t.id = p.id
where r.status = 'approved' and case when sqlc.narg(employee_id)::uuid is null then m.user_id = current_app_user() else m.id = sqlc.narg(employee_id) end
order by r.month desc;

-- name: NotifyPayrollSubmitted :exec
insert into notifications (school_id, user_id, key, title, href)
select distinct r.school_id, m.user_id, 'payroll:' || r.id, 'Payroll for ' || to_char(r.month, 'FMMonth YYYY') || ' needs approval', '/payroll/' || r.id
from payroll_runs r join memberships m on m.school_id = r.school_id and m.role = 'school_admin'
where r.id = $1 and m.user_id is distinct from r.submitted_by
on conflict on constraint notified_once do nothing;

-- name: NotifyPayslips :exec
insert into notifications (school_id, user_id, key, title, href)
select p.school_id, m.user_id, 'payslip:' || p.id, 'Your payslip for ' || to_char(r.month, 'FMMonth YYYY') || ' is ready', '/payslips/' || p.id
from payslips p join payroll_runs r on r.id = p.run_id join employees m on m.id = p.employee_id join memberships z on z.school_id = p.school_id and z.user_id = m.user_id
where r.id = $1
group by p.id, r.id, m.id
on conflict on constraint notified_once do nothing;
