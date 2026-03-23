-- name: AdmissionsYear :one
-- The year families can apply for now. No row means the school isn't taking applications.
select y.id, y.name from schools s join academic_years y on y.id = s.admissions_year_id where s.id = current_school();

-- name: OpenAdmissions :exec
update schools set admissions_year_id = sqlc.narg(year_id), updated_at = now() where id = current_school();

-- name: CreateAdmission :one
insert into admission_applications (school_id, number, year_id, class_id, name, date_of_birth, gender, address, previous_school, guardian, relation, phone, email, online)
values ($1, $2, $3, $4, $5, sqlc.arg(date_of_birth)::text::date, $6, $7, $8, $9, $10, $11, $12, $13) returning id;

-- name: UpdateAdmission :exec
update admission_applications set class_id = $2, name = $3, date_of_birth = sqlc.arg(date_of_birth)::text::date, gender = $4, address = $5, previous_school = $6,
  guardian = $7, relation = $8, phone = $9, email = $10, updated_at = now()
where id = $1;

-- name: LockAdmission :exec
-- Taken before anything that changes an application, so it can't be offered and turned down at once.
select from admission_applications where id = $1 for update;

-- name: GetAdmission :one
select a.id, a.number, a.year_id, y.name as year, a.class_id, c.name as class, a.name, to_char(a.date_of_birth, 'YYYY-MM-DD')::text as date_of_birth, a.gender, a.address, a.previous_school,
  a.guardian, a.relation, a.phone, a.email, a.online, a.status, a.interview_at, coalesce(to_char(a.offer_until, 'YYYY-MM-DD'), '')::text as offer_until, a.student_id, a.created_at
from admission_applications a join academic_years y on y.id = a.year_id join classes c on c.id = a.class_id
where a.id = $1;

-- name: ListAdmissions :many
select a.id, a.number, a.name, c.name as class, a.guardian, a.phone, a.status, a.interview_at, coalesce(to_char(a.offer_until, 'YYYY-MM-DD'), '')::text as offer_until, a.created_at, count(*) over () as total
from admission_applications a join classes c on c.id = a.class_id
where a.year_id = sqlc.arg(year_id) and (sqlc.narg(class_id)::uuid is null or a.class_id = sqlc.narg(class_id))
  and case sqlc.arg(status)::text when '' then true when 'open' then a.status not in ('enrolled', 'rejected', 'withdrawn') else a.status = sqlc.arg(status) end
  and (sqlc.arg(search)::text = '' or strpos(lower(a.name), lower(sqlc.arg(search))) > 0 or strpos(lower(a.guardian), lower(sqlc.arg(search))) > 0
    or lower(a.number) = lower(sqlc.arg(search)) or strpos(a.phone, regexp_replace(sqlc.arg(search), '\s', '', 'g')) > 0)
order by a.created_at desc, a.id
limit 50 offset sqlc.arg(skip)::int;

-- name: ListAdmissionSeats :many
-- For each class in a year: its seats, who has them, and who may still take one.
select c.id, c.name,
  coalesce((select sum(x.capacity) from sections x where x.class_id = c.id and x.year_id = sqlc.arg(year_id)), 0)::bigint as seats,
  (select count(*) from enrollments e join sections x on x.id = e.section_id join students s on s.id = e.student_id where x.class_id = c.id and x.year_id = sqlc.arg(year_id) and s.left_on is null) as students,
  count(a.id) filter (where a.status = 'offered') as offered,
  count(a.id) filter (where a.status in ('new', 'review', 'interview', 'waitlist')) as waiting
from classes c left join admission_applications a on a.class_id = c.id and a.year_id = sqlc.arg(year_id)
group by c.id order by c.position, c.name;

-- name: SetAdmissionStatus :exec
-- A visit or an offer's last day stays only while it matters.
update admission_applications set status = $2,
  interview_at = case when $2 = 'interview' then sqlc.narg(interview_at) else interview_at end,
  offer_until = case when $2 = 'offered' then nullif(sqlc.arg(offer_until)::text, '')::date else offer_until end,
  student_id = sqlc.narg(student_id), updated_at = now()
where id = $1;

-- name: AddAdmissionEvent :one
insert into admission_events (school_id, application_id, status, message, note, created_by) values ($1, $2, $3, $4, $5, current_app_user()) returning id;

-- name: ListAdmissionEvents :many
select e.id, e.status, e.message, e.note, coalesce(u.name, '')::text as by, e.created_at
from admission_events e left join users u on u.id = e.created_by where e.application_id = $1 order by e.created_at desc;

-- name: FindAdmission :one
-- For the family. It takes the number and the mobile number together, and never returns staff notes.
select a.number, a.name, c.name as class, y.name as year, a.status, a.interview_at, coalesce(to_char(a.offer_until, 'YYYY-MM-DD'), '')::text as offer_until,
  coalesce((select e.message from admission_events e where e.application_id = a.id and e.status = a.status order by e.created_at desc limit 1), '')::text as message, a.created_at
from admission_applications a join classes c on c.id = a.class_id join academic_years y on y.id = a.year_id
where upper(a.number) = upper(sqlc.arg(number)) and a.phone = $1;

-- name: GetAdmissionEmail :one
select a.number, a.name, a.guardian, a.email, c.name as class, y.name as year, s.name as school, s.code, e.status, e.message, a.interview_at, coalesce(to_char(a.offer_until, 'FMDD Mon YYYY'), '')::text as offer_until
from admission_events e join admission_applications a on a.id = e.application_id join classes c on c.id = a.class_id join academic_years y on y.id = a.year_id join schools s on s.id = a.school_id
where e.id = $1;

-- name: NotifyAdmission :exec
insert into notifications (school_id, user_id, key, title, href)
select distinct a.school_id, m.user_id, 'admission:' || a.id, 'New application: ' || a.name || ' for ' || case when c.name ~ '^\d' then 'Class ' else '' end || c.name, '/admissions/' || a.id
from admission_applications a join classes c on c.id = a.class_id join memberships m on m.school_id = a.school_id and m.role in ('school_admin', 'principal', 'vice_principal')
where a.id = $1
on conflict on constraint notified_once do nothing;
