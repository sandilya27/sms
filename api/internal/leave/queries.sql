-- name: ListLeave :many
select l.id, l.student_id, l.employee_id, coalesce(s.name, m.name)::text as person, l.kind,
  to_char(l.from_date, 'YYYY-MM-DD')::text as from_date, to_char(l.to_date, 'YYYY-MM-DD')::text as to_date,
  l.reason, l.status, l.note, coalesce(d.name, '')::text as decided_by, l.created_at,
  (l.status = 'pending' and can_decide_leave(l.student_id, l.employee_id, sqlc.arg(decide_scope)::int))::boolean as can_decide,
  (l.status in ('pending', 'approved') and (can_decide_leave(l.student_id, l.employee_id, sqlc.arg(decide_scope)::int)
    or (l.status = 'pending' or l.from_date > current_date) and (m.user_id = current_app_user() or l.requested_by = current_app_user() or l.student_id is not null and can_see_student(l.student_id, 1))))::boolean as can_cancel,
  count(*) over () as total
from leave_requests l
left join students s on s.id = l.student_id
left join employees m on m.id = l.employee_id
left join users d on d.id = l.decided_by
where (l.student_id is not null and can_see_student(l.student_id, sqlc.arg(scope)::int) or l.employee_id is not null and (sqlc.arg(scope)::int >= 3 or m.user_id = current_app_user()))
  and (sqlc.narg(id)::uuid is null or l.id = sqlc.narg(id))
  and (sqlc.arg(waiting)::boolean = false or l.status = 'pending' and can_decide_leave(l.student_id, l.employee_id, sqlc.arg(decide_scope)::int))
order by l.created_at desc, l.id
limit 50 offset sqlc.arg(skip)::int;

-- name: MyEmployeeID :one
select id from employees where user_id = current_app_user() and left_on is null;

-- name: CanSeeStudent :one
select exists (select from students where id = $1 and left_on is null and can_see_student(id, sqlc.arg(scope)::int));

-- name: RequestLeave :one
insert into leave_requests (school_id, student_id, employee_id, kind, from_date, to_date, reason, requested_by)
values ($1, sqlc.narg(student_id), sqlc.narg(employee_id), $2, sqlc.arg(from_date)::text::date, sqlc.arg(to_date)::text::date, $3, current_app_user())
returning id;

-- name: DecideLeave :execrows
update leave_requests set status = $2, note = $3, decided_by = current_app_user(), decided_at = now(), updated_at = now()
where id = $1 and status = 'pending' and can_decide_leave(student_id, employee_id, sqlc.arg(decide_scope)::int);

-- name: CancelLeave :exec
update leave_requests set status = 'cancelled', updated_at = now() where id = $1;
