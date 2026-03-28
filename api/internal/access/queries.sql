-- name: GetSession :one
select u.id as user_id, u.name, coalesce(u.email, '')::text as email, u.must_change_password, u.is_super_admin, s.active_school_id
from sessions s
join users u on u.id = s.user_id
where s.token_hash = $1 and s.expires_at > now() and u.status = 'active';

-- name: ListMemberships :many
select s.id as school_id, s.name, s.colours, s.menu, s.corners, s.motto, s.logo, m.role, m.duties
from memberships m
join schools s on s.id = m.school_id
where m.user_id = $1 and s.status = 'active'
order by s.name, m.role;
