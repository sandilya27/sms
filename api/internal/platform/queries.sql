-- name: ListSchools :many
select s.id, s.name, s.code, s.colours, s.logo, s.status, s.city, count(distinct m.user_id) as people,
  coalesce((select string_agg(i.email, ', ' order by i.email) from invitations i where i.school_id = s.id and i.accepted_at is null and i.takeover <> ''), '')::text as takeover
from schools s
left join memberships m on m.school_id = s.id
group by s.id
order by s.name;

-- name: CreateSchool :one
insert into schools (name, code, email, phone, city, state) values ($1, $2, $3, $4, $5, $6) returning id;

-- name: SetSchoolStatus :execrows
update schools set status = $2, updated_at = now() where id = $1;

-- name: Apply :exec
insert into school_applications (school_name, city, state, contact_name, email, phone) values ($1, $2, $3, $4, $5, $6);

-- name: ListApplications :many
select id, school_name, city, state, contact_name, email, phone, status, reason, created_at
from school_applications
order by status = 'pending' desc, created_at desc
limit 200;

-- name: LockApplication :one
select school_name, city, state, email, phone from school_applications where id = $1 and status = 'pending' for update;

-- name: DecideApplication :exec
update school_applications set status = $2, reason = $3, opened_school = $4, decided_at = now() where id = $1;
