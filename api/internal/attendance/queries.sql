-- name: AttendanceMode :one
select attendance_mode from schools where id = $1;

-- name: ListDayRegisters :many
select x.id as section_id, (c.name || ' ' || x.name)::text as section, r.updated_at as taken_at, coalesce(u.name, '')::text as taken_by,
  (select count(*) from student_attendance a where a.register_id = r.id and a.status = 'absent') as absent,
  (sqlc.arg(scope)::int >= 3 or covers_section(x.id, sqlc.arg(date)::text::date) or exists (
    select from teaching_assignments t join employees m on m.id = t.employee_id
    where t.section_id = x.id and t.subject_id is null and m.user_id = current_app_user()))::boolean as yours
from sections x
join classes c on c.id = x.class_id
join academic_years y on y.id = x.year_id and sqlc.arg(date)::text::date between y.starts_on and y.ends_on
left join attendance_registers r on r.section_id = x.id and r.date = sqlc.arg(date)::text::date and r.period_id is null
left join users u on u.id = r.marked_by
where sqlc.arg(scope)::int >= 3 or teaches_section(x.id) or covers_section(x.id, sqlc.arg(date)::text::date)
order by c.position, c.name, x.name;

-- name: ListPeriodRegisters :many
select x.id as section_id, (c.name || ' ' || x.name)::text as section, r.updated_at as taken_at, coalesce(u.name, '')::text as taken_by,
  (select count(*) from student_attendance a where a.register_id = r.id and a.status = 'absent') as absent,
  p.id as period_id, p.name as period, to_char(p.starts_at, 'HH24:MI')::text as starts_at,
  coalesce(j.name, '')::text as subject, coalesce(cm.name, m.name)::text as teacher
from timetable_slots s
join academic_years y on y.id = s.year_id and sqlc.arg(date)::text::date between y.starts_on and y.ends_on
join sections x on x.id = s.section_id
join classes c on c.id = x.class_id
join periods p on p.id = s.period_id
join teaching_assignments t on t.id = s.assignment_id
left join subjects j on j.id = t.subject_id
join employees m on m.id = s.employee_id
left join cover_lessons v on v.slot_id = s.id and v.date = sqlc.arg(date)::text::date
left join employees cm on cm.id = v.employee_id
left join attendance_registers r on r.section_id = x.id and r.date = sqlc.arg(date)::text::date and r.period_id = p.id
left join users u on u.id = r.marked_by
where s.day = extract(isodow from sqlc.arg(date)::text::date)
  and (sqlc.arg(scope)::int >= 3 or coalesce(cm.user_id, m.user_id) = current_app_user())
order by p.starts_at, c.position, c.name, x.name;

-- name: ListRecentDays :many
-- Every mark taken on each of the last few weeks' days, in the sections the caller teaches or leads.
select to_char(r.date, 'YYYY-MM-DD')::text as date, count(*) as marks, count(*) filter (where a.status <> 'absent') as attended
from attendance_registers r
join student_attendance a on a.register_id = r.id
where r.date > sqlc.arg(date)::text::date - 21 and r.date <= sqlc.arg(date)::text::date
  and (sqlc.arg(scope)::int >= 3 or teaches_section(r.section_id))
group by r.date
order by r.date;

-- name: GetRegister :one
-- Found only for people who may take it.
select (c.name || ' ' || x.name)::text as section, (sqlc.arg(date)::text::date between y.starts_on and y.ends_on)::boolean as in_year,
  coalesce(p.name, '')::text as period, r.updated_at as taken_at, coalesce(u.name, '')::text as taken_by,
  exists (select from timetable_slots s where s.section_id = x.id and s.period_id = p.id and s.day = extract(isodow from sqlc.arg(date)::text::date)) as has_lesson
from sections x
join classes c on c.id = x.class_id
join academic_years y on y.id = x.year_id
left join periods p on p.id = sqlc.narg(period_id)::uuid
left join attendance_registers r on r.section_id = x.id and r.date = sqlc.arg(date)::text::date and r.period_id is not distinct from sqlc.narg(period_id)::uuid
left join users u on u.id = r.marked_by
where x.id = sqlc.arg(section_id)
  and (sqlc.arg(scope)::int >= 3 or teaches_section(x.id) or covers_section(x.id, sqlc.arg(date)::text::date));

-- name: ListRegisterStudents :many
-- Everyone in the section on that date, plus anyone already marked who has moved since.
select s.id, s.name, s.admission_no, coalesce(a.status, '')::text as status, student_on_leave(s.id, sqlc.arg(date)::text::date)::boolean as on_leave
from students s
left join (
  select a.student_id, a.status from student_attendance a join attendance_registers r on r.id = a.register_id
  where r.section_id = sqlc.arg(section_id) and r.date = sqlc.arg(date)::text::date and r.period_id is not distinct from sqlc.narg(period_id)::uuid
) a on a.student_id = s.id
where a.student_id is not null
  or exists (select from enrollments e where e.student_id = s.id and e.section_id = sqlc.arg(section_id))
    and s.admitted_on <= sqlc.arg(date)::text::date and (s.left_on is null or s.left_on >= sqlc.arg(date)::text::date)
order by s.name, s.id;

-- name: SaveRegister :one
insert into attendance_registers (school_id, section_id, date, period_id, marked_by)
values ($1, $2, sqlc.arg(date)::text::date, sqlc.narg(period_id), current_app_user())
on conflict on constraint registers_once do update set marked_by = excluded.marked_by, updated_at = now()
returning id;

-- name: SaveMarks :exec
insert into student_attendance (school_id, register_id, student_id, date, period_id, status)
select r.school_id, r.id, m.student_id, r.date, r.period_id, m.status
from attendance_registers r, (select unnest(sqlc.arg(students)::uuid[]) as student_id, unnest(sqlc.arg(statuses)::text[]) as status) m
where r.id = sqlc.arg(register_id)
order by m.student_id
on conflict on constraint student_marked_once do update set status = excluded.status, register_id = excluded.register_id, updated_at = now()
where (student_attendance.status, student_attendance.register_id) is distinct from (excluded.status, excluded.register_id);

-- name: ListMonthMarks :many
select s.id, s.name, s.admission_no, to_char(a.date, 'YYYY-MM-DD')::text as date, count(*) as lessons,
  count(*) filter (where a.status = 'absent') as missed, count(*) filter (where a.status = 'late') as late, student_on_leave(s.id, a.date)::boolean as excused
from attendance_registers r
join student_attendance a on a.register_id = r.id
join students s on s.id = a.student_id
where r.section_id = $1 and r.date >= sqlc.arg(month)::text::date and r.date < sqlc.arg(month)::text::date + interval '1 month'
  and (sqlc.arg(scope)::int >= 3 or teaches_section(r.section_id))
group by s.id, s.name, s.admission_no, a.date
order by s.name, s.id, a.date;

-- name: ListStudentDays :many
-- The running year, or the last one the school had.
select to_char(a.date, 'YYYY-MM-DD')::text as date, count(*) as lessons,
  count(*) filter (where a.status = 'absent') as missed, count(*) filter (where a.status = 'late') as late, student_on_leave(a.student_id, a.date)::boolean as excused
from student_attendance a
join (select y.starts_on, y.ends_on from academic_years y where y.starts_on <= current_date order by y.starts_on desc limit 1) y on a.date between y.starts_on and y.ends_on
where a.student_id = $1 and can_see_student(a.student_id, sqlc.arg(scope)::int)
group by a.student_id, a.date
order by a.date desc;

-- name: ListStaffDays :many
select to_char(a.date, 'YYYY-MM-DD')::text as date, a.status, (employee_away(a.employee_id, a.date) = 'On leave')::boolean as excused
from staff_attendance a
join employees m on m.id = a.employee_id
join (select y.starts_on, y.ends_on from academic_years y where y.starts_on <= current_date order by y.starts_on desc limit 1) y on a.date between y.starts_on and y.ends_on
where a.employee_id = $1 and (sqlc.arg(scope)::int >= 3 or m.user_id = current_app_user())
order by a.date desc;

-- name: ListStaffForDay :many
select m.id, m.name, m.employee_no, m.job_title, coalesce(a.status, '')::text as status,
  exists (select from leave_requests l where l.employee_id = m.id and l.status = 'approved' and sqlc.arg(date)::text::date between l.from_date and l.to_date) as on_leave
from employees m
left join staff_attendance a on a.employee_id = m.id and a.date = sqlc.arg(date)::text::date
where a.id is not null or m.joined_on <= sqlc.arg(date)::text::date and (m.left_on is null or m.left_on >= sqlc.arg(date)::text::date)
order by m.name, m.id;

-- name: SaveStaffMarks :exec
insert into staff_attendance (school_id, employee_id, date, status, marked_by)
select $1, m.employee_id, sqlc.arg(date)::text::date, m.status, current_app_user()
from (select unnest(sqlc.arg(employees)::uuid[]) as employee_id, unnest(sqlc.arg(statuses)::text[]) as status) m
order by m.employee_id
on conflict on constraint staff_marked_once do update set status = excluded.status, marked_by = excluded.marked_by, updated_at = now()
where staff_attendance.status <> excluded.status;
