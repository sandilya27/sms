-- name: LockActiveStudent :one
-- Held while a student is given a book, a bus seat or a bed.
select name, gender from students where id = $1 and left_on is null for update;

-- name: FindPlaceable :many
-- Students to give a seat or a bed, with what they have now.
select s.id, s.name, s.admission_no, current_section(s.id) as section,
  coalesce(case when sqlc.arg(kind)::text = 'transport'
    then (select r.name from route_assignments a join routes r on r.id = a.route_id where a.student_id = s.id and a.ended_on is null)
    else (select h.name || ', room ' || m.name from room_allocations a join rooms m on m.id = a.room_id join hostels h on h.id = m.hostel_id where a.student_id = s.id and a.ended_on is null) end, '')::text as now_in
from students s
where s.left_on is null and (strpos(lower(s.name), lower(sqlc.arg(search)::text)) > 0 or lower(s.admission_no) = lower(sqlc.arg(search)))
order by s.name, s.id limit 12;

-- name: ListRoutes :many
select r.id, r.name, r.vehicle, r.driver, r.driver_phone, r.seats, (select count(*) from stops t where t.route_id = r.id) as stops,
  (select count(*) from route_assignments a where a.route_id = r.id and a.ended_on is null) as riders
from routes r order by r.name;

-- name: GetRoute :one
select id, name, vehicle, seats, driver, driver_phone from routes where id = $1;

-- name: LockRoute :one
select r.name, r.seats from routes r where r.id = $1 for update;

-- name: CountRiders :one
select count(*) from route_assignments where route_id = $1 and ended_on is null;

-- name: ListStops :many
select t.id, t.name, coalesce(to_char(t.pickup, 'HH24:MI'), '')::text as pickup, coalesce(to_char(t.dropoff, 'HH24:MI'), '')::text as dropoff,
  (select count(*) from route_assignments a where a.stop_id = t.id and a.ended_on is null) as riders
from stops t where t.route_id = $1 order by t.position, t.created_at;

-- name: CreateRoute :one
insert into routes (school_id, name, vehicle, seats, driver, driver_phone) values ($1, $2, $3, $4, $5, $6) returning id;

-- name: UpdateRoute :exec
update routes set name = $2, vehicle = $3, seats = $4, driver = $5, driver_phone = $6, updated_at = now() where id = $1;

-- name: DeleteRoute :exec
delete from routes where id = $1;

-- name: AddStop :exec
insert into stops (school_id, route_id, position, name, pickup, dropoff) values ($1, $2, $3, $4, nullif(sqlc.arg(pickup)::text, '')::time, nullif(sqlc.arg(dropoff)::text, '')::time);

-- name: UpdateStop :execrows
update stops set position = $3, name = $4, pickup = nullif(sqlc.arg(pickup)::text, '')::time, dropoff = nullif(sqlc.arg(dropoff)::text, '')::time, updated_at = now()
where id = $1 and route_id = $2;

-- name: DeleteStop :exec
delete from stops where id = $1;

-- name: StopRoute :one
select route_id from stops where id = $1;

-- name: AddRide :one
insert into route_assignments (school_id, student_id, route_id, stop_id, started_on) values ($1, $2, $3, $4, sqlc.arg(started_on)::text::date) returning id;

-- name: EndRides :exec
update route_assignments set ended_on = greatest(started_on, sqlc.arg(today)::text::date), updated_at = now() where student_id = $1 and ended_on is null;

-- name: EndRide :execrows
update route_assignments set ended_on = greatest(started_on, sqlc.arg(today)::text::date), updated_at = now() where id = $1 and ended_on is null;

-- name: ListRides :many
-- A guardian's number is only for the people who run transport.
select a.id, a.student_id, s.name as student, s.admission_no, current_section(s.id) as section, r.id as route_id, r.name as route, r.vehicle, r.driver, r.driver_phone,
  t.id as stop_id, t.name as stop, coalesce(to_char(t.pickup, 'HH24:MI'), '')::text as pickup, coalesce(to_char(t.dropoff, 'HH24:MI'), '')::text as dropoff, to_char(a.started_on, 'YYYY-MM-DD')::text as started_on,
  case when sqlc.arg(scope)::int >= 3 then coalesce(c.name, '') else '' end::text as guardian, case when sqlc.arg(scope)::int >= 3 then coalesce(c.phone, '') else '' end::text as guardian_phone
from route_assignments a join students s on s.id = a.student_id join routes r on r.id = a.route_id join stops t on t.id = a.stop_id
left join lateral (select g.name, g.phone from student_guardians l join guardians g on g.id = l.guardian_id where l.student_id = s.id and g.phone <> '' order by g.name limit 1) c on true
where a.ended_on is null and can_see_student(s.id, sqlc.arg(scope)::int)
  and (sqlc.narg(student_id)::uuid is null or a.student_id = sqlc.narg(student_id)) and (sqlc.narg(route_id)::uuid is null or a.route_id = sqlc.narg(route_id))
order by r.name, t.position, s.name limit 500;

-- name: ListHostels :many
select h.id, h.name, h.kind, h.warden, h.warden_phone, (select count(*) from rooms m where m.hostel_id = h.id) as rooms,
  coalesce((select sum(m.beds) from rooms m where m.hostel_id = h.id), 0)::bigint as beds,
  (select count(*) from room_allocations a join rooms m on m.id = a.room_id where m.hostel_id = h.id and a.ended_on is null) as taken
from hostels h order by h.name;

-- name: GetHostel :one
select id, name, kind, warden, warden_phone from hostels where id = $1;

-- name: LockHostel :one
select kind from hostels where id = $1 for update;

-- name: HostelOccupants :one
select count(*) as people, count(*) filter (where s.gender = 'female') as girls, count(*) filter (where s.gender = 'male') as boys
from room_allocations a join rooms m on m.id = a.room_id join students s on s.id = a.student_id where m.hostel_id = $1 and a.ended_on is null;

-- name: CreateHostel :one
insert into hostels (school_id, name, kind, warden, warden_phone) values ($1, $2, $3, $4, $5) returning id;

-- name: UpdateHostel :exec
update hostels set name = $2, kind = $3, warden = $4, warden_phone = $5, updated_at = now() where id = $1;

-- name: DeleteHostel :exec
delete from hostels where id = $1;

-- name: ListRooms :many
select m.id, m.name, m.beds, (select count(*) from room_allocations a where a.room_id = m.id and a.ended_on is null) as taken
from rooms m where m.hostel_id = $1 order by length(m.name), m.name;

-- name: AddRoom :execrows
insert into rooms (school_id, hostel_id, name, beds) values ($1, $2, $3, $4) on conflict (hostel_id, lower(name)) do nothing;

-- name: RoomHostel :one
select hostel_id from rooms where id = $1;

-- name: GetRoom :one
select m.name, m.beds, (select count(*) from room_allocations a where a.room_id = m.id and a.ended_on is null) as taken from rooms m where m.id = $1;

-- name: UpdateRoom :exec
update rooms set name = $2, beds = $3, updated_at = now() where id = $1;

-- name: DeleteRoom :exec
delete from rooms where id = $1;

-- name: LastStay :one
-- The first day a student can move in again, so two stays never overlap.
select coalesce(to_char(max(coalesce(ended_on, started_on)), 'YYYY-MM-DD'), '')::text from room_allocations where student_id = $1;

-- name: EndStays :exec
update room_allocations set ended_on = sqlc.arg(day)::text::date, updated_at = now() where student_id = $1 and ended_on is null;

-- name: LockStay :one
select to_char(started_on, 'YYYY-MM-DD')::text from room_allocations where id = $1 and ended_on is null for update;

-- name: EndStay :exec
update room_allocations set ended_on = sqlc.arg(day)::text::date, updated_at = now() where id = $1;

-- name: AddStay :one
insert into room_allocations (school_id, student_id, room_id, started_on) values ($1, $2, $3, sqlc.arg(started_on)::text::date) returning id;

-- name: ListStays :many
select a.id, a.student_id, s.name as student, s.admission_no, current_section(s.id) as section, h.id as hostel_id, h.name as hostel, h.warden, h.warden_phone, m.id as room_id, m.name as room,
  to_char(a.started_on, 'YYYY-MM-DD')::text as started_on, coalesce(to_char(a.ended_on, 'YYYY-MM-DD'), '')::text as ended_on
from room_allocations a join students s on s.id = a.student_id join rooms m on m.id = a.room_id join hostels h on h.id = m.hostel_id
where can_see_student(s.id, sqlc.arg(scope)::int) and (a.ended_on is not null) = sqlc.arg(past)::boolean
  and (sqlc.narg(student_id)::uuid is null or a.student_id = sqlc.narg(student_id)) and (sqlc.narg(hostel_id)::uuid is null or h.id = sqlc.narg(hostel_id))
order by a.ended_on desc nulls first, h.name, length(m.name), m.name, s.name limit 1000;
