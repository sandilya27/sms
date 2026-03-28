-- name: LibraryRules :one
select library_days as days, library_limit as max from schools where id = current_school();

-- name: SetLibraryRules :exec
update schools set library_days = $1, library_limit = $2, updated_at = now() where id = current_school();

-- name: ListBooks :many
select b.id, b.title, b.author, b.category, b.shelf,
  count(k.id) filter (where k.state = 'in_use') as copies,
  count(k.id) filter (where k.state = 'in_use' and not exists (select from loans l where l.copy_id = k.id and l.returned_on is null)) as available,
  count(*) over () as total
from books b left join book_copies k on k.book_id = b.id
where (sqlc.arg(category)::text = '' or b.category = sqlc.arg(category))
  and (sqlc.arg(search)::text = '' or strpos(lower(b.title), lower(sqlc.arg(search))) > 0 or strpos(lower(b.author), lower(sqlc.arg(search))) > 0
    or b.isbn = replace(sqlc.arg(search), '-', '') or exists (select from book_copies n where n.book_id = b.id and lower(n.number) = lower(sqlc.arg(search))))
group by b.id order by b.title, b.id
limit 50 offset sqlc.arg(skip)::int;

-- name: ListBookCategories :many
select distinct category from books where category <> '' order by category;

-- name: GetBook :one
select id, title, author, isbn, category, shelf from books where id = $1;

-- name: ListCopies :many
-- Who has each copy is only for the people who run the library.
select k.id, k.number, k.state, (l.id is not null)::boolean as lent, coalesce(to_char(l.due_on, 'YYYY-MM-DD'), '')::text as due_on,
  case when sqlc.arg(scope)::int >= 3 then coalesce(s.name, m.name, '') else '' end::text as borrower
from book_copies k left join loans l on l.copy_id = k.id and l.returned_on is null
left join students s on s.id = l.student_id left join employees m on m.id = l.employee_id
where k.book_id = $1 order by k.number;

-- name: CreateBook :one
insert into books (school_id, title, author, isbn, category, shelf) values ($1, $2, $3, $4, $5, $6) returning id;

-- name: UpdateBook :execrows
update books set title = $2, author = $3, isbn = $4, category = $5, shelf = $6, updated_at = now() where id = $1;

-- name: DeleteBook :execrows
delete from books where id = $1;

-- name: AddCopy :execrows
insert into book_copies (school_id, book_id, number) values ($1, $2, $3) on conflict (school_id, lower(number)) do nothing;

-- name: LockCopy :one
select k.id, k.number, k.state, b.title from book_copies k join books b on b.id = k.book_id where k.id = $1 for update of k;

-- name: LockCopyByNumber :one
select k.id, k.number, k.state, b.title from book_copies k join books b on b.id = k.book_id where lower(k.number) = lower(sqlc.arg(number)) for update of k;

-- name: SetCopyState :exec
update book_copies set state = $2, updated_at = now() where id = $1;

-- name: CopyLoan :one
select l.id, coalesce(s.name, m.name, '')::text as borrower, to_char(l.due_on, 'YYYY-MM-DD')::text as due_on, greatest(0, sqlc.arg(today)::text::date - l.due_on)::int as days_late
from loans l left join students s on s.id = l.student_id left join employees m on m.id = l.employee_id
where l.copy_id = $1 and l.returned_on is null;

-- name: EndLoan :exec
update loans set returned_on = greatest(lent_on, sqlc.arg(today)::text::date), lost = $2, updated_at = now() where id = $1;

-- name: Lend :one
insert into loans (school_id, copy_id, student_id, employee_id, lent_on, due_on) values ($1, $2, $3, $4, sqlc.arg(lent_on)::text::date, sqlc.arg(due_on)::text::date) returning id;

-- name: CountLoans :one
select count(*) from loans where student_id = $1 and returned_on is null;

-- name: LockEmployee :one
select name from employees where id = $1 and left_on is null for share;

-- name: RenewLoan :execrows
update loans set due_on = greatest(due_on, sqlc.arg(due_on)::text::date), updated_at = now() where id = $1 and returned_on is null;

-- name: ListLoans :many
select l.id, b.id as book_id, b.title, k.number, coalesce(s.name, m.name, '')::text as borrower, l.student_id, l.employee_id, coalesce(current_section(l.student_id), '')::text as section,
  to_char(l.lent_on, 'YYYY-MM-DD')::text as lent_on, to_char(l.due_on, 'YYYY-MM-DD')::text as due_on, coalesce(to_char(l.returned_on, 'YYYY-MM-DD'), '')::text as returned_on, l.lost, count(*) over () as total
from loans l join book_copies k on k.id = l.copy_id join books b on b.id = k.book_id
left join students s on s.id = l.student_id left join employees m on m.id = l.employee_id
where (sqlc.arg(scope)::int >= 3 or l.student_id is not null and can_see_student(l.student_id, 1) or m.user_id = current_app_user())
  and (sqlc.narg(student_id)::uuid is null or l.student_id = sqlc.narg(student_id))
  and case sqlc.arg(show)::text when 'out' then l.returned_on is null when 'overdue' then l.returned_on is null and l.due_on < sqlc.arg(today)::text::date when 'returned' then l.returned_on is not null else true end
  and (sqlc.arg(search)::text = '' or strpos(lower(b.title), lower(sqlc.arg(search))) > 0 or strpos(lower(coalesce(s.name, m.name, '')), lower(sqlc.arg(search))) > 0 or lower(k.number) = lower(sqlc.arg(search)))
order by l.returned_on desc nulls first, l.due_on, l.id
limit 50 offset sqlc.arg(skip)::int;

-- name: FindBorrowers :many
select id, name, 'student'::text as kind, admission_no as number, current_section(id) as detail, (select count(*) from loans l where l.student_id = students.id and l.returned_on is null) as holding
from students where left_on is null and (strpos(lower(name), lower(sqlc.arg(search)::text)) > 0 or lower(admission_no) = lower(sqlc.arg(search)))
union all
select id, name, 'employee', employee_no, job_title, (select count(*) from loans l where l.employee_id = employees.id and l.returned_on is null)
from employees where left_on is null and (strpos(lower(name), lower(sqlc.arg(search))) > 0 or lower(employee_no) = lower(sqlc.arg(search)))
order by 2, 1 limit 12;

-- name: RemindLoans :exec
select remind_loans(sqlc.arg(today)::text::date);
