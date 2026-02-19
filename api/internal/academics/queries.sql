-- name: ListAcademicYears :many
select id, name, to_char(starts_on, 'YYYY-MM-DD')::text as starts_on, to_char(ends_on, 'YYYY-MM-DD')::text as ends_on
from academic_years
order by academic_years.starts_on desc;

-- name: CreateAcademicYear :one
insert into academic_years (school_id, name, starts_on, ends_on)
values ($1, $2, sqlc.arg(starts_on)::text::date, sqlc.arg(ends_on)::text::date)
returning id;

-- name: ListClasses :many
select id, name from classes order by position, name;

-- name: CreateClass :one
insert into classes (school_id, name, position)
values ($1, $2, (select coalesce(max(position), 0) + 1 from classes))
returning id;

-- name: DeleteClass :execrows
delete from classes where id = $1;

-- name: ListSubjects :many
select id, name from subjects order by name;

-- name: CreateSubject :one
insert into subjects (school_id, name) values ($1, $2) returning id;

-- name: DeleteSubject :execrows
delete from subjects where id = $1;

-- name: ListSections :many
select s.id, s.year_id, s.class_id, c.name as class_name, s.name, s.capacity, y.name as year_name,
  (select count(*) from enrollments e join students st on st.id = e.student_id
   where e.section_id = s.id and st.left_on is null) as students,
  coalesce((select m.name from teaching_assignments t join employees m on m.id = t.employee_id
   where t.section_id = s.id and t.subject_id is null), '')::text as class_teacher
from sections s
join classes c on c.id = s.class_id
join academic_years y on y.id = s.year_id
where (sqlc.narg(year_id)::uuid is null or s.year_id = sqlc.narg(year_id))
  and (sqlc.narg(section_id)::uuid is null or s.id = sqlc.narg(section_id))
  and (sqlc.arg(scope)::int >= 3 or exists (
    select from teaching_assignments a join employees m on m.id = a.employee_id
    where a.section_id = s.id and m.user_id = current_app_user() and m.left_on is null))
order by c.position, c.name, s.name;

-- name: CreateSection :one
insert into sections (school_id, year_id, class_id, name, capacity) values ($1, $2, $3, $4, $5) returning id;

-- name: UpdateSection :execrows
update sections set name = $2, capacity = $3, updated_at = now() where id = $1;

-- name: DeleteSection :execrows
delete from sections where id = $1;

-- name: LockSection :one
select capacity, year_id from sections where id = $1 for no key update;

-- name: CountSeats :one
select count(*) from enrollments e join students s on s.id = e.student_id
where e.section_id = $1 and s.left_on is null;

-- name: Enroll :exec
insert into enrollments (school_id, student_id, year_id, section_id) values ($1, $2, $3, $4)
on conflict (school_id, student_id, year_id) do update set section_id = excluded.section_id, updated_at = now();

-- name: ListAssignments :many
select t.id, coalesce(s.name, '')::text as subject, m.id as employee_id, m.name as teacher
from teaching_assignments t
join employees m on m.id = t.employee_id
left join subjects s on s.id = t.subject_id
where t.section_id = $1
order by t.subject_id is not null, s.name;

-- name: SaveAssignment :exec
insert into teaching_assignments (school_id, section_id, subject_id, employee_id) values ($1, $2, $3, $4)
on conflict on constraint assignments_one_teacher do update set employee_id = excluded.employee_id, updated_at = now();

-- name: DeleteAssignment :execrows
delete from teaching_assignments where id = $1 and section_id = $2;
