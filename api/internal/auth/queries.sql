-- name: GetUserByEmail :one
select id, name, password_hash, status from users where email = sqlc.arg(email)::text;

-- name: GetUser :one
select id, coalesce(email, '')::text as email, name, password_hash, status from users where id = $1;

-- name: FindStudentLogin :one
select u.id, u.name, u.password_hash, u.status from users u where u.id = find_student_login(sqlc.arg(code)::text, sqlc.arg(admission_no)::text);

-- name: CountAttempt :one
insert into auth_throttle (key, attempts, window_ends)
values ($1, 1, now() + sqlc.arg(window_seconds)::int * interval '1 second')
on conflict (key) do update set
  attempts    = case when auth_throttle.window_ends < now() then 1 else auth_throttle.attempts + 1 end,
  window_ends = case when auth_throttle.window_ends < now() then excluded.window_ends else auth_throttle.window_ends end
returning attempts;

-- name: ForgiveAttempt :exec
update auth_throttle set attempts = greatest(attempts - 1, 0) where key = $1;

-- name: ClearAttempts :exec
delete from auth_throttle where key = $1;

-- name: CreateSession :exec
insert into sessions (token_hash, user_id, active_school_id, ip, user_agent, expires_at)
values ($1, $2, $3, $4, $5, $6);

-- name: SetActiveSchool :exec
update sessions set active_school_id = $2 where token_hash = $1;

-- name: DeleteSession :exec
delete from sessions where token_hash = $1;

-- name: DeleteOtherSessions :exec
delete from sessions where user_id = $1 and token_hash <> $2;

-- name: DeleteUserSessions :exec
delete from sessions where user_id = $1;

-- name: CreateResetToken :exec
insert into auth_tokens (token_hash, user_id, expires_at) values ($1, $2, $3);

-- name: UseResetToken :one
update auth_tokens t set used_at = now()
from users u
where t.token_hash = $1 and t.used_at is null and t.expires_at > now()
  and u.id = t.user_id and u.status = 'active'
returning u.id, coalesce(u.email, '')::text as email;

-- name: SetPassword :exec
update users set password_hash = $2, must_change_password = false, updated_at = now() where id = $1;

-- name: ExpireUserTokens :exec
update auth_tokens set used_at = now() where user_id = $1 and used_at is null;

-- name: AuditEvent :exec
select audit_event(sqlc.arg(action)::text, sqlc.narg(user_id)::uuid, sqlc.narg(school_id)::uuid, sqlc.arg(request_id)::text, sqlc.arg(detail)::jsonb);

-- name: DeleteExpiredSessions :execrows
delete from sessions where expires_at < now();

-- name: DeleteExpiredTokens :execrows
delete from auth_tokens where expires_at < now() - interval '1 day';

-- name: DeleteExpiredThrottle :execrows
delete from auth_throttle where window_ends < now();
