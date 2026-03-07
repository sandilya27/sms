-- name: GetGradeScale :one
select bands, pass_percent from grade_scales where school_id = $1;

-- name: SaveGradeScale :exec
insert into grade_scales (school_id, bands, pass_percent) values ($1, $2, $3)
on conflict (school_id) do update set bands = excluded.bands, pass_percent = excluded.pass_percent, updated_at = now();

-- name: ListExams :many
select e.id, e.name, e.published_at, count(p.id) as papers,
  coalesce(to_char(min(p.date), 'YYYY-MM-DD'), '')::text as starts_on, coalesce(to_char(max(p.date), 'YYYY-MM-DD'), '')::text as ends_on
from exams e left join exam_subjects p on p.exam_id = e.id
where e.year_id = $1
group by e.id
order by min(p.date) desc nulls first, e.created_at desc;

-- name: GetExam :one
select e.id, e.name, e.year_id, y.name as year, e.published_at,
  to_char(y.starts_on, 'YYYY-MM-DD')::text as year_starts, to_char(y.ends_on, 'YYYY-MM-DD')::text as year_ends
from exams e join academic_years y on y.id = e.year_id
where e.id = $1;

-- name: LockExam :one
-- "for update" to publish or change papers. ShareExam lets many teachers save marks at once, but never while that happens.
select id, name, year_id, published_at from exams where id = $1 for update;

-- name: ShareExam :exec
select from exams where id = $1 for share;

-- name: SharePaperExam :exec
select from exams where id = (select p.exam_id from exam_subjects p where p.id = $1) for share;

-- name: CreateExam :one
insert into exams (school_id, year_id, name) values ($1, $2, $3) returning id;

-- name: CopyPapers :exec
-- Dates are left out: they belong to the older exam.
insert into exam_subjects (school_id, exam_id, class_id, subject_id, max_marks, internal_max)
select p.school_id, sqlc.arg(to_exam)::uuid, p.class_id, p.subject_id, p.max_marks, p.internal_max from exam_subjects p where p.exam_id = sqlc.arg(from_exam);

-- name: RenameExam :execrows
update exams set name = $2, updated_at = now() where id = $1;

-- name: DeleteExam :execrows
delete from exams where id = $1;

-- name: SetExamPublished :exec
update exams set published_at = case when sqlc.arg(published)::boolean then now() end, updated_at = now() where id = $1;

-- name: ListPapers :many
select p.id, p.class_id, p.subject_id, j.name as subject, p.max_marks, p.internal_max, coalesce(to_char(p.date, 'YYYY-MM-DD'), '')::text as date,
  coalesce(to_char(p.starts_at, 'HH24:MI'), '')::text as starts_at, coalesce(to_char(p.ends_at, 'HH24:MI'), '')::text as ends_at
from exam_subjects p join subjects j on j.id = p.subject_id
where p.exam_id = $1
order by p.date nulls last, p.starts_at, j.name;

-- name: SavePaper :exec
insert into exam_subjects (school_id, exam_id, class_id, subject_id, max_marks, internal_max, date, starts_at, ends_at)
values ($1, $2, $3, $4, $5, $6, nullif(sqlc.arg(date)::text, '')::date, nullif(sqlc.arg(starts_at)::text, '')::time, nullif(sqlc.arg(ends_at)::text, '')::time)
on conflict on constraint exam_subjects_once do update set max_marks = excluded.max_marks, internal_max = excluded.internal_max,
  date = excluded.date, starts_at = excluded.starts_at, ends_at = excluded.ends_at, updated_at = now()
where (exam_subjects.max_marks, exam_subjects.internal_max, exam_subjects.date, exam_subjects.starts_at, exam_subjects.ends_at)
  is distinct from (excluded.max_marks, excluded.internal_max, excluded.date, excluded.starts_at, excluded.ends_at);

-- name: DropPapers :exec
delete from exam_subjects where exam_id = $1 and class_id = $2 and subject_id <> all (sqlc.arg(keep)::uuid[]);

-- name: MarksAbovePaper :one
-- Marks that no longer fit after a paper's maximum was lowered or its internal part removed.
select count(*) from marks m join exam_subjects p on p.id = m.paper_id
where p.exam_id = $1 and (m.score > p.max_marks or m.internal > p.internal_max or m.internal is not null and p.internal_max = 0);

-- name: ListMarkSheets :many
-- Each section's papers, with how many students are done. Teachers see the sections they teach.
select x.id as section_id, (c.name || ' ' || x.name)::text as section, p.id as paper_id, j.name as subject,
  (select count(*) from enrollments e join students s on s.id = e.student_id and s.left_on is null where e.section_id = x.id) as students,
  (select count(*) from enrollments e join students s on s.id = e.student_id and s.left_on is null
   join marks m on m.student_id = s.id and m.paper_id = p.id
   where e.section_id = x.id and (m.absent or m.score is not null) and (p.internal_max = 0 or m.internal is not null)) as done,
  (sqlc.arg(scope)::int >= 3 or enters_marks(x.id, p.subject_id))::boolean as yours
from exams a
join sections x on x.year_id = a.year_id
join classes c on c.id = x.class_id
join exam_subjects p on p.exam_id = a.id and p.class_id = x.class_id
join subjects j on j.id = p.subject_id
where a.id = $1 and (sqlc.arg(scope)::int >= 3 or teaches_section(x.id))
order by c.position, c.name, x.name, j.name;

-- name: GetMarkSheet :one
-- Found only for people who may enter these marks.
select a.id as exam_id, a.name as exam, a.published_at, (c.name || ' ' || x.name)::text as section, j.name as subject, p.max_marks, p.internal_max
from exam_subjects p
join exams a on a.id = p.exam_id
join sections x on x.id = sqlc.arg(section_id) and x.class_id = p.class_id and x.year_id = a.year_id
join classes c on c.id = x.class_id
join subjects j on j.id = p.subject_id
where p.id = sqlc.arg(paper_id) and (sqlc.arg(scope)::int >= 3 or enters_marks(x.id, p.subject_id));

-- name: ListMarks :many
select s.id, s.name, s.admission_no, coalesce(m.absent, false)::boolean as absent, m.score, m.internal
from enrollments e join students s on s.id = e.student_id and s.left_on is null
left join marks m on m.student_id = s.id and m.paper_id = sqlc.arg(paper_id)
where e.section_id = sqlc.arg(section_id)
order by s.name, s.id;

-- name: SaveMark :exec
insert into marks (school_id, paper_id, student_id, absent, score, internal) values ($1, $2, $3, $4, sqlc.narg(score)::float8, sqlc.narg(internal)::float8)
on conflict on constraint marks_once do update set absent = excluded.absent, score = excluded.score, internal = excluded.internal, updated_at = now()
where (marks.absent, marks.score, marks.internal) is distinct from (excluded.absent, excluded.score, excluded.internal);

-- name: ClearMark :exec
delete from marks where paper_id = $1 and student_id = $2;

-- name: GetResultSheet :one
select a.name as exam, a.published_at, y.name as year, (c.name || ' ' || x.name)::text as section,
  (sqlc.arg(scope)::int >= 3 or exists (
    select from teaching_assignments t join employees m on m.id = t.employee_id
    where t.section_id = x.id and t.subject_id is null and m.user_id = current_app_user() and m.left_on is null))::boolean as yours
from exams a
join academic_years y on y.id = a.year_id
join sections x on x.id = sqlc.arg(section_id) and x.year_id = a.year_id
join classes c on c.id = x.class_id
where a.id = sqlc.arg(exam_id) and (sqlc.arg(scope)::int >= 3 or teaches_section(x.id));

-- name: ListResultStudents :many
-- Everyone who sits the exam: in the section now, in a class that has papers.
select s.id, s.name, s.admission_no, coalesce(to_char(s.date_of_birth, 'YYYY-MM-DD'), '')::text as date_of_birth, x.id as section_id, (c.name || ' ' || x.name)::text as section,
  coalesce(r.body, '')::text as remark,
  coalesce((select m.name from teaching_assignments t join employees m on m.id = t.employee_id where t.section_id = x.id and t.subject_id is null), '')::text as class_teacher,
  coalesce((select string_agg(g.name, ', ' order by g.name) from student_guardians l join guardians g on g.id = l.guardian_id where l.student_id = s.id), '')::text as guardians
from exams a
join sections x on x.year_id = a.year_id and (sqlc.narg(section_id)::uuid is null or x.id = sqlc.narg(section_id))
join classes c on c.id = x.class_id
join enrollments e on e.section_id = x.id
join students s on s.id = e.student_id and s.left_on is null
left join remarks r on r.exam_id = a.id and r.student_id = s.id
where a.id = sqlc.arg(exam_id) and exists (select from exam_subjects p where p.exam_id = a.id and p.class_id = x.class_id)
order by c.position, c.name, x.name, s.name, s.id;

-- name: ListResultMarks :many
select e.student_id, p.subject_id, j.name as subject, p.max_marks, p.internal_max, coalesce(m.absent, false)::boolean as absent, m.score, m.internal
from exams a
join sections x on x.year_id = a.year_id and (sqlc.narg(section_id)::uuid is null or x.id = sqlc.narg(section_id))
join enrollments e on e.section_id = x.id
join students s on s.id = e.student_id and s.left_on is null
join exam_subjects p on p.exam_id = a.id and p.class_id = x.class_id
join subjects j on j.id = p.subject_id
left join marks m on m.paper_id = p.id and m.student_id = e.student_id
where a.id = sqlc.arg(exam_id)
order by e.student_id, j.name;

-- name: ListExamAttendance :many
-- Days attended in the exam's year, so far. Missing 2 of 8 periods counts as 0.75, as on the attendance page.
select student_id, count(*) as days, coalesce(sum(attended), 0)::float8 as attended from (
  select a.student_id, a.date, avg(case when a.status = 'absent' then 0 else 1 end) as attended
  from exams x join academic_years y on y.id = x.year_id
  join student_attendance a on a.date between y.starts_on and y.ends_on
  where x.id = $1
  group by a.student_id, a.date) d
group by student_id;

-- name: SaveRemark :exec
insert into remarks (school_id, exam_id, student_id, body) values ($1, $2, $3, $4)
on conflict on constraint remarks_once do update set body = excluded.body, updated_at = now() where remarks.body <> excluded.body;

-- name: DeleteRemark :exec
delete from remarks where exam_id = $1 and student_id = $2;

-- name: CreateReportCards :exec
insert into report_cards (school_id, exam_id, student_id, section_id, data)
select sqlc.arg(school_id), sqlc.arg(exam_id), (r->>'studentId')::uuid, (r->>'sectionId')::uuid, r->'card'
from jsonb_array_elements(sqlc.arg(cards)::jsonb) as r;

-- name: DeleteReportCards :exec
delete from report_cards where exam_id = $1;

-- name: NotifyReportCards :exec
insert into notifications (school_id, user_id, key, title, href)
select distinct r.school_id, p.user_id, 'report:' || r.exam_id || ':' || s.id, s.name || '''s report card for ' || a.name || ' is ready', '/students/' || s.id || '/results'
from report_cards r
join exams a on a.id = r.exam_id
join students s on s.id = r.student_id
cross join lateral (
  select s.user_id union select g.user_id from student_guardians l join guardians g on g.id = l.guardian_id where l.student_id = s.id
) p
where r.exam_id = $1 and p.user_id is not null
on conflict on constraint notified_once do nothing;

-- name: WithdrawReportNotices :exec
delete from notifications where key like 'report:' || sqlc.arg(exam_id)::uuid || ':%';

-- name: ListStudentCards :many
select r.id, a.name as exam, y.name as year, a.published_at, (r.data->>'percent')::float8 as percent, (r.data->>'grade')::text as grade, (r.data->>'passed')::boolean as passed
from report_cards r join exams a on a.id = r.exam_id join academic_years y on y.id = a.year_id
where r.student_id = $1 and can_see_student(r.student_id, sqlc.arg(scope)::int)
order by a.published_at desc;

-- name: ListStudentPapers :many
-- What is still to come.
select a.name as exam, j.name as subject, to_char(p.date, 'YYYY-MM-DD')::text as date, to_char(p.starts_at, 'HH24:MI')::text as starts_at, to_char(p.ends_at, 'HH24:MI')::text as ends_at, p.max_marks
from enrollments e
join sections x on x.id = e.section_id
join exams a on a.year_id = e.year_id
join exam_subjects p on p.exam_id = a.id and p.class_id = x.class_id
join subjects j on j.id = p.subject_id
where e.student_id = $1 and can_see_student(e.student_id, sqlc.arg(scope)::int) and p.date >= current_date
order by p.date, p.starts_at;

-- name: GetReportCard :one
select r.id, r.student_id, r.exam_id, r.data from report_cards r where r.id = $1 and can_see_student(r.student_id, sqlc.arg(scope)::int);

-- name: ListSectionCards :many
select r.id, r.student_id, r.data from report_cards r
where r.exam_id = $1 and r.section_id = $2 and (sqlc.arg(scope)::int >= 3 or teaches_section(r.section_id))
order by r.data->>'student', r.id;

-- name: ReportLook :one
select s.colours, coalesce(l.image, ''::bytea)::bytea as logo from schools s left join school_logos l on l.school_id = s.id where s.id = $1;
