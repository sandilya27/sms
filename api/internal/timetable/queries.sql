-- name: ListPeriods :many
select id, name, to_char(starts_at, 'HH24:MI')::text as starts_at, to_char(ends_at, 'HH24:MI')::text as ends_at from periods order by periods.starts_at;

-- name: CreatePeriod :one
insert into periods (school_id, name, starts_at, ends_at) values ($1, $2, sqlc.arg(starts_at)::text::time, sqlc.arg(ends_at)::text::time) returning id;

-- name: UpdatePeriod :execrows
update periods set name = $2, starts_at = sqlc.arg(starts_at)::text::time, ends_at = sqlc.arg(ends_at)::text::time, updated_at = now() where id = $1;

-- name: DeletePeriod :execrows
delete from periods where id = $1;

-- name: ListTimetableSections :many
select x.id, (c.name || ' ' || x.name)::text as name, y.name as year
from sections x join classes c on c.id = x.class_id join academic_years y on y.id = x.year_id
where y.ends_on >= current_date
  and (sqlc.narg(section_id)::uuid is null or x.id = sqlc.narg(section_id))
  and (sqlc.arg(scope)::int >= 3 or exists (select from enrollments e where e.section_id = x.id and can_see_student(e.student_id, 1)))
order by y.starts_on, c.position, c.name, x.name;

-- name: ListLessons :many
select s.id, s.day, s.period_id, s.assignment_id, coalesce(j.name, '')::text as subject, m.name as teacher
from timetable_slots s
join teaching_assignments a on a.id = s.assignment_id
join employees m on m.id = s.employee_id
left join subjects j on j.id = a.subject_id
where s.section_id = $1
order by s.day;

-- name: SetLesson :execrows
insert into timetable_slots (school_id, year_id, section_id, day, period_id, assignment_id, employee_id)
select a.school_id, x.year_id, x.id, sqlc.arg(day)::int, sqlc.arg(period_id)::uuid, a.id, a.employee_id
from teaching_assignments a join sections x on x.id = a.section_id
where a.id = sqlc.arg(assignment_id) and x.id = sqlc.arg(section_id)
on conflict on constraint slots_section_free do update set assignment_id = excluded.assignment_id, employee_id = excluded.employee_id, updated_at = now();

-- name: ClearLesson :exec
delete from timetable_slots where section_id = $1 and day = $2 and period_id = $3;

-- name: ListMyLessons :many
-- One week of the signed-in teacher's lessons, with the ones they cover for others.
with days as (select d::date as date from generate_series(sqlc.arg(from_date)::text::date, sqlc.arg(from_date)::text::date + 6, interval '1 day') d),
lessons as (
  select d.date, s.*, c.employee_id as cover_id
  from days d
  join academic_years y on d.date between y.starts_on and y.ends_on
  join timetable_slots s on s.year_id = y.id and s.day = extract(isodow from d.date)
  left join cover_lessons c on c.slot_id = s.id and c.date = d.date
)
select to_char(l.date, 'YYYY-MM-DD')::text as date, l.period_id, p.name as period, to_char(p.starts_at, 'HH24:MI')::text as starts_at, to_char(p.ends_at, 'HH24:MI')::text as ends_at,
  l.section_id, (c.name || ' ' || x.name)::text as section, coalesce(j.name, '')::text as subject,
  coalesce(case when m.user_id = current_app_user() then cm.name end, '')::text as covered_by,
  (case when m.user_id = current_app_user() then '' else m.name end)::text as covering_for
from lessons l
join periods p on p.id = l.period_id
join sections x on x.id = l.section_id
join classes c on c.id = x.class_id
join teaching_assignments a on a.id = l.assignment_id
left join subjects j on j.id = a.subject_id
join employees m on m.id = l.employee_id
left join employees cm on cm.id = l.cover_id
where m.user_id = current_app_user() or cm.user_id = current_app_user()
order by l.date, p.starts_at;

-- name: ListCover :many
-- Lessons whose teacher is away on a date, and lessons that already have cover.
select s.id as slot_id, s.period_id, p.name as period, to_char(p.starts_at, 'HH24:MI')::text as starts_at,
  (c.name || ' ' || x.name)::text as section, coalesce(j.name, '')::text as subject, m.name as teacher, employee_away(m.id, sqlc.arg(date)::text::date)::text as reason,
  v.employee_id as cover_id, coalesce(cm.name, '')::text as cover, coalesce(employee_away(v.employee_id, sqlc.arg(date)::text::date), '')::text as cover_away
from academic_years y
join timetable_slots s on s.year_id = y.id and s.day = extract(isodow from sqlc.arg(date)::text::date)
join periods p on p.id = s.period_id
join sections x on x.id = s.section_id
join classes c on c.id = x.class_id
join teaching_assignments a on a.id = s.assignment_id
left join subjects j on j.id = a.subject_id
join employees m on m.id = s.employee_id
left join cover_lessons v on v.slot_id = s.id and v.date = sqlc.arg(date)::text::date
left join employees cm on cm.id = v.employee_id
where sqlc.arg(date)::text::date between y.starts_on and y.ends_on
  and (v.id is not null or employee_away(m.id, sqlc.arg(date)::text::date) <> '')
order by p.starts_at, c.position, x.name;

-- name: ListFreeTeachers :many
select p.id as period_id, m.id, m.name
from periods p cross join employees m
where m.kind = 'teacher' and m.left_on is null and employee_away(m.id, sqlc.arg(date)::text::date) = ''
  and not exists (
    select from timetable_slots s join academic_years y on y.id = s.year_id and sqlc.arg(date)::text::date between y.starts_on and y.ends_on
    where s.employee_id = m.id and s.period_id = p.id and s.day = extract(isodow from sqlc.arg(date)::text::date))
  and not exists (select from cover_lessons c where c.employee_id = m.id and c.period_id = p.id and c.date = sqlc.arg(date)::text::date)
order by p.starts_at, m.name;

-- name: SetCover :one
insert into cover_lessons (school_id, slot_id, period_id, date, employee_id)
select s.school_id, s.id, s.period_id, sqlc.arg(date)::text::date, sqlc.arg(employee_id)::uuid
from timetable_slots s join academic_years y on y.id = s.year_id and sqlc.arg(date)::text::date between y.starts_on and y.ends_on
where s.id = sqlc.arg(slot_id) and s.day = extract(isodow from sqlc.arg(date)::text::date)
on conflict on constraint cover_once do update set employee_id = excluded.employee_id, updated_at = now()
returning period_id;

-- name: RemoveCover :execrows
delete from cover_lessons where slot_id = $1 and date = sqlc.arg(date)::text::date;
