-- name: GetSchool :one
select name, code, colours, phone, email, address, city, state, pin, attendance_mode from schools where id = $1;

-- name: UpdateSchool :exec
update schools set name = $2, colours = $3, phone = $4, email = $5, address = $6, city = $7, state = $8, pin = $9, attendance_mode = $10, updated_at = now()
where id = $1;

-- name: LockSchool :exec
select from schools where id = $1 for update;

-- name: ListMembers :many
select m.id, u.name, coalesce(u.email, '')::text as email, m.role, m.user_id = current_app_user() as is_me
from memberships m join users u on u.id = m.user_id
order by u.name, m.role;

-- name: DeleteMembership :one
delete from memberships where id = $1 returning role;

-- name: IsAdmin :one
select exists (select from memberships where user_id = $1 and role = 'school_admin');

-- name: RemoveStaffRoles :exec
delete from memberships where user_id = $1 and role not in ('parent', 'student');

-- name: CountAdmins :one
select count(*) from memberships where role = 'school_admin';

-- name: ListInvitations :many
select id, email, role, created_at, coalesce(expires_at < now(), false)::boolean as expired
from invitations where accepted_at is null order by created_at desc;

-- name: DeleteInvitation :execrows
delete from invitations where id = $1 and accepted_at is null;

-- name: InviteEmployee :one
insert into invitations (school_id, email, role, employee_id)
select school_id, email, sqlc.arg(role), id from employees where employees.id = sqlc.arg(employee_id) and email <> '' and left_on is null
on conflict (school_id, email, role) where accepted_at is null
  do update set employee_id = excluded.employee_id, token_hash = null, expires_at = null, updated_at = now()
returning id;

-- name: InviteGuardian :one
insert into invitations (school_id, email, role, guardian_id)
select school_id, email, 'parent', id from guardians where guardians.id = sqlc.arg(guardian_id) and email <> ''
on conflict (school_id, email, role) where accepted_at is null
  do update set guardian_id = excluded.guardian_id, token_hash = null, expires_at = null, updated_at = now()
returning id;

-- name: InviteFirstAdmin :one
insert into invitations (school_id, email, role) values ($1, $2, 'school_admin')
on conflict (school_id, email, role) where accepted_at is null do update set token_hash = null, expires_at = null, updated_at = now()
returning id;

-- name: SetInvitationToken :one
update invitations i set token_hash = $2, expires_at = $3, updated_at = now()
from schools s
where i.id = $1 and i.accepted_at is null and s.id = i.school_id
returning i.email, i.role, s.name as school;

-- name: WithdrawStaleInvitations :exec
delete from invitations i
where i.accepted_at is null and (
  exists (select from guardians g where g.id = i.guardian_id and g.email <> i.email)
  or exists (select from employees m where m.id = i.employee_id and (m.email <> i.email or m.left_on is not null)));

-- name: SetStudentPassword :one
select set_student_password(sqlc.arg(student_id)::uuid, sqlc.arg(password_hash)::text);

-- name: ListStudentsWithoutAccount :many
select s.id, s.name, s.admission_no from students s join enrollments e on e.student_id = s.id
where e.section_id = $1 and s.left_on is null and s.user_id is null
order by s.name, s.id;

-- name: RemoveStudentRole :exec
delete from memberships m using students s where s.id = $1 and m.user_id = s.user_id and m.role = 'student';
