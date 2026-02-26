-- name: ListAnnouncements :many
select a.id, a.title, a.body, a.audience, coalesce(c.name || ' ' || x.name, '')::text as section, a.emailed, coalesce(u.name, '')::text as author, a.created_at,
  count(*) over () as total
from announcements a
left join sections x on x.id = a.section_id
left join classes c on c.id = x.class_id
left join users u on u.id = a.created_by
where sqlc.arg(scope)::int >= 3 or in_audience(a.audience, a.section_id, current_app_user())
order by a.created_at desc, a.id
limit 50 offset sqlc.arg(skip)::int;

-- name: CreateAnnouncement :one
insert into announcements (school_id, title, body, audience, section_id, emailed, created_by)
values ($1, $2, $3, $4, sqlc.narg(section_id), $5, current_app_user()) returning id;

-- name: DeleteAnnouncement :execrows
delete from announcements where id = $1;

-- name: GetAnnouncement :one
select a.title, a.body, s.name as school from announcements a join schools s on s.id = a.school_id where a.id = $1;

-- name: ListAnnouncementReaders :many
select distinct u.id, u.email::text as email
from announcements a join memberships m on m.school_id = a.school_id join users u on u.id = m.user_id
where a.id = $1 and u.email is not null and u.id <> a.created_by and in_audience(a.audience, a.section_id, u.id);

-- name: NotifyAnnouncement :exec
insert into notifications (school_id, user_id, key, title, href)
select distinct a.school_id, m.user_id, 'announcement:' || a.id, a.title, '/announcements'
from announcements a join memberships m on m.school_id = a.school_id
where a.id = $1 and m.user_id <> a.created_by and in_audience(a.audience, a.section_id, m.user_id)
on conflict on constraint notified_once do nothing;

-- name: NotifyLeaveRequested :exec
-- Student leave goes to the class teacher, or to the school's leaders if there isn't one.
with l as (select l.*, coalesce(s.name, m.name) as person from leave_requests l left join students s on s.id = l.student_id left join employees m on m.id = l.employee_id where l.id = $1),
teacher as (
  select m.user_id from l
  join enrollments e on e.student_id = l.student_id
  join academic_years y on y.id = e.year_id and current_date between y.starts_on and y.ends_on
  join teaching_assignments t on t.section_id = e.section_id and t.subject_id is null
  join employees m on m.id = t.employee_id and m.left_on is null
  where m.user_id is not null
)
insert into notifications (school_id, user_id, key, title, href)
select distinct l.school_id, p.user_id, 'leave:' || l.id, l.person || ' has asked for leave', '/leave'
from l, (select user_id from teacher union select m.user_id from memberships m where m.role in ('school_admin', 'principal', 'vice_principal') and not exists (select from teacher)) p
where p.user_id <> l.requested_by
on conflict on constraint notified_once do nothing;

-- name: NotifyLeaveDecided :exec
insert into notifications (school_id, user_id, key, title, href)
select l.school_id, p.user_id, 'leave-decided:' || l.id, 'Leave ' || l.status || ' for ' || coalesce(s.name, m.name), '/leave'
from leave_requests l
left join students s on s.id = l.student_id
left join employees m on m.id = l.employee_id
cross join lateral (
  select l.requested_by as user_id union select m.user_id union select s.user_id
  union select g.user_id from student_guardians k join guardians g on g.id = k.guardian_id where k.student_id = l.student_id
) p
where l.id = $1 and p.user_id is not null and p.user_id <> current_app_user()
on conflict on constraint notified_once do nothing;

-- name: NotifyAbsent :exec
-- Tells guardians once per day, however many periods were missed. Approved leave needs no message.
insert into notifications (school_id, user_id, key, title, href)
select distinct a.school_id, g.user_id, 'absent:' || a.student_id || ':' || a.date, s.name || ' was marked absent on ' || to_char(a.date, 'FMDD Mon'), '/students/' || s.id || '/attendance'
from student_attendance a
join students s on s.id = a.student_id
join student_guardians l on l.student_id = s.id
join guardians g on g.id = l.guardian_id
where a.register_id = $1 and a.status = 'absent' and g.user_id is not null and not student_on_leave(a.student_id, a.date)
on conflict on constraint notified_once do nothing;

-- name: WithdrawAbsent :exec
-- A corrected mark takes back the message if nobody has read it.
delete from notifications n using student_attendance a
where a.register_id = $1 and n.key = 'absent:' || a.student_id || ':' || a.date and n.read_at is null
  and not exists (select from student_attendance b where b.student_id = a.student_id and b.date = a.date and b.status = 'absent');

-- name: NotifyCover :exec
insert into notifications (school_id, user_id, key, title, href)
select v.school_id, e.user_id, 'cover:' || v.slot_id || ':' || v.date, 'You are covering ' || c.name || ' ' || x.name || ', ' || p.name || ' on ' || to_char(v.date, 'FMDD Mon'), '/timetable/mine'
from cover_lessons v
join employees e on e.id = v.employee_id
join timetable_slots s on s.id = v.slot_id
join sections x on x.id = s.section_id
join classes c on c.id = x.class_id
join periods p on p.id = v.period_id
where v.slot_id = $1 and v.date = sqlc.arg(date)::text::date and e.user_id is not null
on conflict on constraint notified_once do nothing;

-- name: WithdrawNotifications :exec
delete from notifications where key = $1 and read_at is null;

-- name: ListNotifications :many
select id, title, href, created_at, (read_at is not null)::boolean as read from notifications
where user_id = current_app_user() order by created_at desc, id limit 50;

-- name: CountUnread :one
select count(*) from notifications where user_id = current_app_user() and read_at is null;

-- name: MarkAllRead :exec
update notifications set read_at = now() where user_id = current_app_user() and read_at is null;
