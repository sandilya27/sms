-- name: ListAuditLogs :many
select a.id, a.created_at, a.action, a.table_name, a.old_row, a.new_row, a.request_id, u.name as user_name
from audit_logs a
left join users u on u.id = a.user_id
where sqlc.arg(before)::bigint = 0 or a.id < sqlc.arg(before)::bigint
order by a.id desc
limit 50;
