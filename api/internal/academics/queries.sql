-- name: ListAcademicYears :many
select id, name, to_char(starts_on, 'YYYY-MM-DD')::text as starts_on, to_char(ends_on, 'YYYY-MM-DD')::text as ends_on
from academic_years
order by academic_years.starts_on desc;

-- name: CreateAcademicYear :one
insert into academic_years (school_id, name, starts_on, ends_on)
values ($1, $2, sqlc.arg(starts_on)::text::date, sqlc.arg(ends_on)::text::date)
returning id;
