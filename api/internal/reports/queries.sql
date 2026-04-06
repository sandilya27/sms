-- name: AttendanceByStudent :many
-- A day counts once however many periods it had, so half a day missed is half a day.
with days as (
  select a.student_id, r.section_id, a.date, count(*) as lessons, count(*) filter (where a.status = 'absent') as missed, count(*) filter (where a.status = 'late') as late
  from attendance_registers r join student_attendance a on a.register_id = r.id
  where r.date between sqlc.arg(from_date)::text::date and sqlc.arg(to_date)::text::date
  group by a.student_id, r.section_id, a.date
)
select s.id, s.name, s.admission_no, (c.name || ' ' || x.name)::text as section, x.id as section_id, (s.left_on is not null)::boolean as has_left,
  count(*) as days, sum(1 - d.missed::float8 / d.lessons)::float8 as attended, count(*) filter (where d.late > 0) as late,
  count(*) filter (where d.missed > 0 and student_on_leave(s.id, d.date)) as excused
from days d
join students s on s.id = d.student_id
join sections x on x.id = d.section_id
join classes c on c.id = x.class_id
join academic_years y on y.id = x.year_id
group by s.id, s.name, s.admission_no, s.left_on, x.id, x.name, c.name, c.position, y.starts_on
order by y.starts_on, c.position, c.name, x.name, s.name, s.id;

-- name: FeesByStudent :many
-- Everything billed for a year: its fees, and other charges sent while it ran. Each student is under the class they had that year.
select s.id, s.name, s.admission_no, coalesce(e.section, '')::text as section,
  sum(b.billed)::bigint as billed, sum(b.waived)::bigint as waived, sum(b.paid - b.refunded)::bigint as paid, sum(b.balance)::bigint as balance,
  coalesce(sum(b.balance) filter (where b.balance > 0 and i.due_on < sqlc.arg(today)::text::date), 0)::bigint as overdue
from invoices i
join invoice_balances b on b.id = i.id
join students s on s.id = i.student_id
join academic_years y on y.id = sqlc.arg(year_id)
left join fee_structures f on f.id = i.structure_id
left join lateral (
  select c.name || ' ' || x.name as section, c.position, c.name as class, x.name as letter
  from enrollments n join sections x on x.id = n.section_id join classes c on c.id = x.class_id where n.student_id = s.id and n.year_id = y.id
) e on true
where (f.year_id = y.id or i.structure_id is null and i.issued_on between y.starts_on and y.ends_on) and (i.voided_at is null or b.balance <> 0)
group by s.id, s.name, s.admission_no, e.section, e.position, e.class, e.letter
order by e.position nulls last, e.class, e.letter, s.name, s.id;

-- name: MoneyByMonth :many
-- When the money moved, for every month of the year up to now.
select to_char(m, 'YYYY-MM')::text as month,
  coalesce((select sum(p.amount) from payments p where p.received_on >= m::date and p.received_on < (m + interval '1 month')::date), 0)::bigint as received,
  coalesce((select sum(r.amount) from refunds r where r.refunded_on >= m::date and r.refunded_on < (m + interval '1 month')::date), 0)::bigint as refunded
from academic_years y, generate_series(date_trunc('month', y.starts_on::timestamp), least(y.ends_on, sqlc.arg(today)::text::date)::timestamp, interval '1 month') m
where y.id = sqlc.arg(year_id)
order by m;

-- name: PublishedExams :many
select a.id, a.name, y.name as year from exams a join academic_years y on y.id = a.year_id
where a.published_at is not null order by y.starts_on desc, a.published_at desc;

-- name: ExamCards :many
-- From the report cards as published, so the report always agrees with them.
select r.section_id, (r.data ->> 'section')::text as section, (r.data ->> 'percent')::float8 as percent, (r.data ->> 'grade')::text as grade, (r.data ->> 'passed')::boolean as passed,
  (r.data -> 'subjects')::jsonb as subjects, (r.data -> 'scale')::jsonb as scale
from report_cards r join sections x on x.id = r.section_id join classes c on c.id = x.class_id
where r.exam_id = $1
order by c.position, c.name, x.name, r.id;
