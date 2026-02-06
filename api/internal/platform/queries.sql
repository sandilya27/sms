-- name: ListSchools :many
select s.id, s.name, s.code, s.colours, s.status, count(distinct m.user_id) as people
from schools s
left join memberships m on m.school_id = s.id
group by s.id
order by s.name;
