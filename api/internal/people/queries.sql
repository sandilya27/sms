-- name: ListStudents :many
select s.id, s.admission_no, s.name, 
  coalesce(c.name || ' ' || x.name, '')::text as section, count(*) over () as total
from students s
left join enrollments e on e.student_id = s.id and case
  when sqlc.narg(section_id)::uuid is not null then e.section_id = sqlc.narg(section_id)
  else e.year_id = (select y.id from academic_years y where current_date between y.starts_on and y.ends_on limit 1) end
left join sections x on x.id = e.section_id
left join classes c on c.id = x.class_id
where can_see_student(s.id, sqlc.arg(scope)::int)
  and (sqlc.arg(search)::text = '' or s.name ilike '%' || sqlc.arg(search) || '%' or s.admission_no ilike sqlc.arg(search) || '%')
  and (sqlc.narg(section_id)::uuid is null or e.id is not null)
  and (s.left_on is not null) = sqlc.arg(has_left)::boolean
order by s.name, s.id
limit 50 offset sqlc.arg(skip)::int;

-- name: GetStudent :one
select id, admission_no, name, to_char(date_of_birth, 'YYYY-MM-DD')::text as date_of_birth, gender, address,
  to_char(admitted_on, 'YYYY-MM-DD')::text as admitted_on, coalesce(to_char(left_on, 'YYYY-MM-DD'), '')::text as left_on, (user_id is not null)::boolean as can_sign_in
from students
where id = $1 and can_see_student(id, sqlc.arg(scope)::int);

-- name: CreateStudent :one
insert into students (school_id, admission_no, name, date_of_birth, gender, address, admitted_on, left_on)
values ($1, $2, $3, sqlc.arg(date_of_birth)::text::date, $4, $5, sqlc.arg(admitted_on)::text::date, nullif(sqlc.arg(left_on)::text, '')::date)
returning id;

-- name: UpdateStudent :execrows
update students set admission_no = $2, name = $3, date_of_birth = sqlc.arg(date_of_birth)::text::date, gender = $4, address = $5,
  admitted_on = sqlc.arg(admitted_on)::text::date, left_on = nullif(sqlc.arg(left_on)::text, '')::date, updated_at = now()
where id = $1;

-- name: ListEnrollments :many
select e.section_id, y.name as year, (c.name || ' ' || x.name)::text as section, (y.ends_on >= current_date)::boolean as is_open
from enrollments e
join academic_years y on y.id = e.year_id
join sections x on x.id = e.section_id
join classes c on c.id = x.class_id
where e.student_id = $1
order by y.starts_on desc;

-- name: ListGuardians :many
select g.id, g.name, g.phone, g.email, l.relation, (g.user_id is not null)::boolean as can_sign_in,
  exists (select from invitations i where i.guardian_id = g.id and i.accepted_at is null) as invited
from student_guardians l
join guardians g on g.id = l.guardian_id
where l.student_id = $1
order by g.name;

-- name: SaveGuardian :one
insert into guardians (school_id, name, phone, email) values ($1, $2, $3, $4)
on conflict (school_id, phone, lower(name)) where phone <> '' do update
  set email = case when excluded.email = '' then guardians.email else excluded.email end, updated_at = now()
returning id;

-- name: GuardianHasEmail :one
select exists (select from guardians where phone = $1 and lower(name) = lower(sqlc.arg(name)) and email <> '')::boolean;

-- name: UpdateGuardian :execrows
update guardians set name = $2, phone = $3, email = $4, updated_at = now() where id = $1;

-- name: LinkGuardian :exec
insert into student_guardians (school_id, student_id, guardian_id, relation) values ($1, $2, $3, $4)
on conflict (school_id, student_id, guardian_id) do update set relation = excluded.relation;

-- name: UnlinkGuardian :execrows
delete from student_guardians where student_id = $1 and guardian_id = $2;

-- name: ListEmployees :many
select id, employee_no, name, kind, job_title, count(*) over () as total
from employees
where (sqlc.arg(scope)::int >= 3 or user_id = current_app_user())
  and (sqlc.arg(search)::text = '' or name ilike '%' || sqlc.arg(search) || '%' or employee_no ilike sqlc.arg(search) || '%')
  and (sqlc.arg(kind)::text = '' or kind = sqlc.arg(kind))
  and (left_on is not null) = sqlc.arg(has_left)::boolean
order by name, id
limit 50 offset sqlc.arg(skip)::int;

-- name: GetEmployee :one
select m.id, m.user_id, m.employee_no, m.name, m.kind, m.job_title, m.phone, m.email, to_char(m.joined_on, 'YYYY-MM-DD')::text as joined_on,
  coalesce(to_char(m.left_on, 'YYYY-MM-DD'), '')::text as left_on,
  exists (select from invitations i where i.employee_id = m.id and i.accepted_at is null) as invited
from employees m
where m.id = $1 and (sqlc.arg(scope)::int >= 3 or m.user_id = current_app_user());

-- name: CreateEmployee :one
insert into employees (school_id, employee_no, name, kind, job_title, phone, email, joined_on, left_on)
values ($1, $2, $3, $4, $5, $6, $7, sqlc.arg(joined_on)::text::date, nullif(sqlc.arg(left_on)::text, '')::date)
returning id;

-- name: UpdateEmployee :one
update employees set employee_no = $2, name = $3, kind = $4, job_title = $5, phone = $6, email = $7,
  joined_on = sqlc.arg(joined_on)::text::date, left_on = nullif(sqlc.arg(left_on)::text, '')::date, updated_at = now()
where id = $1
returning user_id;

-- name: TakenAdmissionNumbers :many
select lower(admission_no)::text from students where lower(admission_no) = any (sqlc.arg(numbers)::text[]);

-- name: TakenEmployeeNumbers :many
select lower(employee_no)::text from employees where lower(employee_no) = any (sqlc.arg(numbers)::text[]);

-- name: ListMatches :many
select source, target from import_matches where list = $1;

-- name: SaveMatch :exec
insert into import_matches (school_id, list, source, target) values ($1, $2, $3, $4)
on conflict (school_id, list, source) do update set target = excluded.target, updated_at = now()
where import_matches.target <> excluded.target;

-- name: GetPromotion :one
-- A section, the year after it and the class above it. Either may not exist yet.
select x.id, x.year_id, y.name as year, (c.name || ' ' || x.name)::text as section, x.class_id, c.name as class,
  n.id as next_year_id, coalesce(n.name, '')::text as next_year, u.id as next_class_id, coalesce(u.name, '')::text as next_class
from sections x
join academic_years y on y.id = x.year_id
join classes c on c.id = x.class_id
left join academic_years n on n.id = (select z.id from academic_years z where z.starts_on > y.starts_on order by z.starts_on limit 1)
left join classes u on u.id = (select k.id from classes k where (k.position, k.name) > (c.position, c.name) order by k.position, k.name limit 1)
where x.id = $1;

-- name: ListPromotionStudents :many
-- With each student's latest published result in the section's year, and where they already are next year.
select s.id, s.name, s.admission_no, n.section_id as next_section_id, r.data as card
from enrollments e
join students s on s.id = e.student_id and s.left_on is null
left join enrollments n on n.student_id = s.id and n.year_id = sqlc.narg(next_year_id)::uuid
left join report_cards r on r.id = (
  select k.id from report_cards k join exams a on a.id = k.exam_id
  where k.student_id = s.id and a.year_id = e.year_id order by a.published_at desc limit 1)
where e.section_id = $1
order by s.name, s.id;

-- name: ListPromotionSections :many
select x.id, (c.name || ' ' || x.name)::text as section, (x.class_id = sqlc.arg(class_id))::boolean as repeats, x.capacity,
  (select count(*) from enrollments e join students s on s.id = e.student_id where e.section_id = x.id and s.left_on is null) as students
from sections x join classes c on c.id = x.class_id
where x.year_id = sqlc.arg(year_id) and x.class_id in (sqlc.arg(class_id), sqlc.narg(next_class_id))
order by c.position, c.name, x.name;

-- name: MarkStudentLeft :exec
update students set left_on = greatest(current_date, admitted_on), updated_at = now() where id = $1 and left_on is null;

-- name: CopySections :execrows
-- From the year before. Students and teachers are not copied.
insert into sections (school_id, year_id, class_id, name, capacity)
select x.school_id, y.id, x.class_id, x.name, x.capacity
from academic_years y
join sections x on x.year_id = (select z.id from academic_years z where z.starts_on < y.starts_on order by z.starts_on desc limit 1)
where y.id = $1
on conflict do nothing;
