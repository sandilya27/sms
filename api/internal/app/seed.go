package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/admissions"
	"github.com/sandilya27/sms/api/internal/auth"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/exams"
	"github.com/sandilya27/sms/api/internal/facilities"
	"github.com/sandilya27/sms/api/internal/fees"
	"github.com/sandilya27/sms/api/internal/library"
	"github.com/sandilya27/sms/api/internal/payroll"
	"github.com/sandilya27/sms/api/internal/people"
)

// DemoPassword is shared by every demo account. Seed refuses to run in production.
const DemoPassword = "demo-school-2026"

// Seed adds two demo schools with one person per role. It is safe to run again.
func Seed(ctx context.Context, owner *pgx.Conn) error {
	hash := auth.HashPassword(DemoPassword)
	return pgx.BeginFunc(ctx, owner, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `select set_config('app.action', 'seed', true)`)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
insert into schools (name, code, colours, menu, motto, created_at) values
  ('Greenfield Public School', 'greenfield', 'bottle', 'colour', 'Learn, grow, serve', '2026-02-02'),
  ('St. Mary''s High School', 'st-marys', 'maroon', 'light', 'Truth and light', '2026-02-03')
on conflict (code) do nothing`); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
insert into academic_years (school_id, name, starts_on, ends_on)
select id, y.name, y.starts_on::date, y.ends_on::date from schools,
  (values ('2026–27', '2026-04-01', '2027-03-31'), ('2025–26', '2025-04-01', '2026-03-31'), ('2024–25', '2024-04-01', '2025-03-31')) y (name, starts_on, ends_on)
where code in ('greenfield', 'st-marys')
on conflict (school_id, name) do nothing`); err != nil {
			return err
		}
		for _, p := range []struct {
			email, name string
			super       bool
			roles       map[string]string // school code: role
		}{
			{"owner@demo.test", "Platform Owner", true, nil},
			{"admin@demo.test", "Kavita Menon", false, map[string]string{"greenfield": "school_admin"}},
			{"principal@demo.test", "Thomas Iyer", false, map[string]string{"greenfield": "principal"}},
			{"vice@demo.test", "Farah Khan", false, map[string]string{"greenfield": "vice_principal"}},
			{"teacher@demo.test", "Daniel Roy", false, map[string]string{"greenfield": "teacher"}},
			{"accounts@demo.test", "Meera Joshi", false, map[string]string{"greenfield": "accountant"}},
			{"student@demo.test", "Aarav Nair", false, map[string]string{"greenfield": "student"}},
			{"parent@demo.test", "Sunita Nair", false, map[string]string{"greenfield": "parent", "st-marys": "parent"}},
			{"staff@demo.test", "Joseph Paul", false, map[string]string{"greenfield": "staff"}},
			{"admin2@demo.test", "Grace D'Souza", false, map[string]string{"st-marys": "school_admin"}},
		} {
			if _, err = tx.Exec(ctx, `insert into users (email, name, password_hash, is_super_admin) values ($1, $2, $3, $4) on conflict (email) do nothing`,
				p.email, p.name, hash, p.super); err != nil {
				return err
			}
			for school, role := range p.roles {
				if _, err = tx.Exec(ctx, `
insert into memberships (school_id, user_id, role)
select s.id, u.id, $3 from schools s, users u where s.code = $1 and u.email = $2
on conflict do nothing`, school, p.email, role); err != nil {
					return err
				}
			}
		}
		if _, err = tx.Exec(ctx, demoPeople); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, demoDailyUse); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, demoAttendance); err != nil {
			return err
		}
		if err = seedExams(ctx, tx); err != nil {
			return err
		}
		if err = seedFees(ctx, tx); err != nil {
			return err
		}
		if err = seedAdmissions(ctx, tx); err != nil {
			return err
		}
		if err = seedPayroll(ctx, tx); err != nil {
			return err
		}
		return seedFacilities(ctx, tx)
	})
}

// demoPeople fills schools that have no classes yet, so running it again changes nothing.
const demoPeople = `
create temp table fresh on commit drop as
  select s.id as school_id, s.code, y.id as year_id from schools s join academic_years y on y.school_id = s.id and y.name = '2026–27'
  where s.code in ('greenfield', 'st-marys') and not exists (select from classes c where c.school_id = s.id);

update schools set phone = '+91 80 5550 0142', email = 'office@greenfield.test', address = '14 Lake Road', city = 'Bengaluru', state = 'Karnataka', pin = '560034'
  where id in (select school_id from fresh where code = 'greenfield');
update schools set phone = '+91 484 555 0117', email = 'office@st-marys.test', address = '2 Church Street', city = 'Kochi', state = 'Kerala', pin = '682001'
  where id in (select school_id from fresh where code = 'st-marys');

insert into classes (school_id, name, position) select school_id, n::text, n from fresh, generate_series(1, 5) n;
insert into subjects (school_id, name) select school_id, unnest(array['English', 'Hindi', 'Mathematics', 'Science', 'Social Studies']) from fresh;
insert into sections (school_id, year_id, class_id, name, capacity)
  select f.school_id, f.year_id, c.id, x.name, 30 from fresh f join classes c on c.school_id = f.school_id, (values ('A'), ('B')) x (name);

insert into employees (school_id, user_id, employee_no, name, kind, job_title, phone, email, joined_on)
  select f.school_id, u.id, e.no, e.name, e.kind, e.title, '+9198450001' || right(e.no, 2), coalesce(u.email, ''), date '2022-06-01'
  from fresh f join (values
    ('greenfield', 'E001', 'Kavita Menon', 'staff', 'Administrator', 'admin@demo.test'),
    ('greenfield', 'E002', 'Thomas Iyer', 'teacher', 'Principal', 'principal@demo.test'),
    ('greenfield', 'E003', 'Farah Khan', 'teacher', 'Vice Principal', 'vice@demo.test'),
    ('greenfield', 'E004', 'Daniel Roy', 'teacher', 'Class teacher', 'teacher@demo.test'),
    ('greenfield', 'E005', 'Meera Joshi', 'staff', 'Accountant', 'accounts@demo.test'),
    ('greenfield', 'E006', 'Joseph Paul', 'staff', 'Office assistant', 'staff@demo.test'),
    ('greenfield', 'E007', 'Lakshmi Pillai', 'teacher', 'Mathematics teacher', null),
    ('greenfield', 'E008', 'Imran Sheikh', 'teacher', 'Science teacher', null),
    ('st-marys', 'E001', 'Grace D''Souza', 'staff', 'Administrator', 'admin2@demo.test'),
    ('st-marys', 'E002', 'Anil Varghese', 'teacher', 'Class teacher', null)
  ) e (code, no, name, kind, title, email) on e.code = f.code left join users u on u.email = e.email;

insert into students (school_id, user_id, admission_no, name, date_of_birth, gender, address, admitted_on)
  select school_id, (select id from users where email = 'student@demo.test'), 'G-1001', 'Aarav Nair', date '2015-08-14', 'male', '22 Park View, Bengaluru', date '2021-06-01' from fresh where code = 'greenfield'
  union all
  select school_id, null, 'M-2001', 'Diya Nair', '2017-11-03', 'female', '22 Park View, Bengaluru', '2023-06-01' from fresh where code = 'st-marys';
insert into students (school_id, admission_no, name, date_of_birth, gender, admitted_on)
  select school_id, upper(left(code, 1)) || '-' || (3000 + n),
    (array['Ananya','Rohan','Priya','Kabir','Ishita','Arjun','Sana','Vihaan','Nisha','Dev','Tara'])[1 + n % 11] || ' ' ||
    (array['Sharma','Reddy','Patel','Thomas','Bose','Khan','Gowda'])[1 + n % 7],
    date '2016-01-10' + n * 9, case when n % 11 % 2 = 0 then 'female' else 'male' end, date '2022-06-01'
  from fresh, generate_series(0, 59) n;
insert into enrollments (school_id, student_id, year_id, section_id)
  select f.school_id, s.id, f.year_id, x.id
  from fresh f
  join (select *, row_number() over (partition by school_id order by admission_no) - 1 as n from students) s on s.school_id = f.school_id
  join classes c on c.school_id = f.school_id and c.position = case when s.name in ('Aarav Nair', 'Diya Nair') then 5 else 5 - s.n % 5 end
  join sections x on x.class_id = c.id and x.name = case when s.n % 3 = 2 then 'B' else 'A' end;

insert into guardians (school_id, user_id, name, phone, email)
  select school_id, (select id from users where email = 'parent@demo.test'), 'Sunita Nair', '+919845012345', 'parent@demo.test' from fresh;
insert into guardians (school_id, name, phone)
  select s.school_id, 'Suresh ' || split_part(s.name, ' ', 2), '+9197' || lpad(right(s.admission_no, 4), 8, '4')
  from students s join fresh using (school_id) where s.name not like '% Nair';
insert into student_guardians (school_id, student_id, guardian_id, relation)
  select s.school_id, s.id, g.id, case when g.name = 'Sunita Nair' then 'mother' else 'father' end
  from students s join fresh using (school_id)
  join guardians g on g.school_id = s.school_id and (g.name = 'Sunita Nair' and s.name like '% Nair' or g.phone = '+9197' || lpad(right(s.admission_no, 4), 8, '4'));

insert into teaching_assignments (school_id, section_id, employee_id, subject_id)
  select f.school_id, x.id, m.id, j.id
  from fresh f join classes c on c.school_id = f.school_id and c.position = 5 join sections x on x.class_id = c.id and x.name = 'A'
  join (values ('greenfield', 'E004', null), ('greenfield', 'E004', 'English'), ('greenfield', 'E007', 'Mathematics'), ('greenfield', 'E008', 'Science'), ('st-marys', 'E002', null)) t (code, no, subject) on t.code = f.code
  join employees m on m.school_id = f.school_id and m.employee_no = t.no
  left join subjects j on j.school_id = f.school_id and j.name = t.subject;
`

// demoDailyUse fills Greenfield if it has no periods yet: a school day, Class 5 A's week and two announcements.
const demoDailyUse = `
create temp table fresh_day on commit drop as
  select s.id as school_id from schools s where s.code = 'greenfield' and not exists (select from periods p where p.school_id = s.id);

insert into periods (school_id, name, starts_at, ends_at)
  select school_id, p.name, p.starts::time, p.ends::time from fresh_day, (values
    ('Period 1', '08:30', '09:10'), ('Period 2', '09:10', '09:50'), ('Period 3', '09:50', '10:30'),
    ('Period 4', '10:50', '11:30'), ('Period 5', '11:30', '12:10'), ('Period 6', '12:10', '12:50'),
    ('Period 7', '13:30', '14:10'), ('Period 8', '14:10', '14:50')) p (name, starts, ends);
insert into timetable_slots (school_id, year_id, section_id, day, period_id, assignment_id, employee_id)
  select f.school_id, x.year_id, x.id, d, p.id, t.id, t.employee_id
  from fresh_day f
  join classes c on c.school_id = f.school_id and c.name = '5'
  join sections x on x.class_id = c.id and x.name = 'A'
  cross join generate_series(1, 6) d
  join (select *, row_number() over (partition by school_id order by starts_at) as n from periods) p on p.school_id = f.school_id and (d < 6 or p.n <= 4)
  join (select a.*, j.name as subject from teaching_assignments a join subjects j on j.id = a.subject_id) t
    on t.section_id = x.id and t.subject = (array['English', 'Mathematics', 'Science'])[1 + (d + p.n) % 3];
insert into announcements (school_id, title, body, audience, created_by, created_at)
  select f.school_id, a.title, a.body, a.audience, u.id, a.at::timestamptz
  from fresh_day f join users u on u.email = 'admin@demo.test', (values
    ('Annual sports day', 'Sports day is on Saturday, 28 February, from 8:30 am at the school ground. Families are welcome.', 'everyone', '2026-02-16 10:00+05:30'),
    ('Staff meeting on Friday', 'We will meet in the library at 3 pm to plan the new academic year.', 'staff', '2026-02-18 09:15+05:30')) a (title, body, audience, at);
`

// demoAttendance gives Greenfield registers for the three weeks before today, if it has none,
// so the home page has something to show on any date.
const demoAttendance = `
create temp table fresh_marks on commit drop as
  select s.id as school_id, u.id as user_id, d::date as date
  from schools s, users u, generate_series(current_date - 20, current_date - 1, interval '1 day') d
  where s.code = 'greenfield' and u.email = 'admin@demo.test' and extract(isodow from d) < 7
    and not exists (select from attendance_registers r where r.school_id = s.id);
insert into attendance_registers (school_id, section_id, date, marked_by)
  select f.school_id, x.id, f.date, f.user_id
  from fresh_marks f join sections x on x.school_id = f.school_id join academic_years y on y.id = x.year_id and f.date between y.starts_on and y.ends_on;
insert into student_attendance (school_id, register_id, student_id, date, status)
  select r.school_id, r.id, s.id, r.date, case when n < 6 then 'absent' when n < 9 then 'late' else 'present' end
  from attendance_registers r join fresh_marks f on f.school_id = r.school_id and f.date = r.date
  join enrollments e on e.section_id = r.section_id join students s on s.id = e.student_id
  cross join lateral (select abs(hashtext(s.admission_no || r.date)) % 100 as n) x;
`

// demoExams gives Greenfield a finished half-yearly exam and a final exam that is being marked, if it has no exams.
const demoExams = `
create temp table fresh_exams on commit drop as
  select e.*, gen_random_uuid() as id from (
    select y.school_id, y.id as year_id, x.name, x.starts::date from schools s join academic_years y on y.school_id = s.id and y.name = '2026–27',
      (values ('Half-yearly', '2026-09-14'), ('Final', '2027-03-01')) x (name, starts)
    where s.code = 'greenfield' and not exists (select from exams e where e.school_id = s.id)) e;
insert into exams (id, school_id, year_id, name) select id, school_id, year_id, name from fresh_exams;
insert into exam_subjects (school_id, exam_id, class_id, subject_id, max_marks, internal_max, date, starts_at, ends_at)
  select f.school_id, f.id, c.id, j.id, 80, 20, f.starts + j.n, '09:00', '11:30'
  from fresh_exams f join classes c on c.school_id = f.school_id
  join (select *, row_number() over (partition by school_id order by name)::int - 1 as n from subjects) j on j.school_id = f.school_id;
insert into marks (school_id, paper_id, student_id, score, internal)
  select p.school_id, p.id, s.id, 34 + (h.able * 3 + h.day) % 47, 11 + (h.able + h.day) % 10
  from fresh_exams f join exam_subjects p on p.exam_id = f.id
  join sections x on x.class_id = p.class_id and x.year_id = f.year_id
  join enrollments e on e.section_id = x.id join students s on s.id = e.student_id
  join subjects j on j.id = p.subject_id join classes c on c.id = p.class_id
  cross join lateral (select abs(hashtext(s.admission_no)) % 13 as able, abs(hashtext(s.admission_no || j.name)) % 12 as day) h
  where f.name = 'Half-yearly' or c.name = '5' and x.name = 'A' and j.name = 'Mathematics';
insert into remarks (school_id, exam_id, student_id, body)
  select s.school_id, f.id, s.id, (array[
    'A steady term. Reads well and asks good questions.', 'Works hard in class. More practice at home will help with written answers.',
    'Cheerful and helpful. Should take more care with presentation.'])[1 + abs(hashtext(s.admission_no)) % 3]
  from fresh_exams f join sections x on x.year_id = f.year_id join classes c on c.id = x.class_id and c.name = '5' and x.name = 'A'
  join enrollments e on e.section_id = x.id join students s on s.id = e.student_id
  where f.name = 'Half-yearly';
`

func seedExams(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, demoExams); err != nil {
		return err
	}
	var school, exam uuid.UUID
	err := tx.QueryRow(ctx, `select school_id, id from fresh_exams where name = 'Half-yearly'`).Scan(&school, &exam)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // it already has exams
	}
	if err != nil {
		return err
	}
	return exams.Publish(ctx, tx, school, exam)
}

const demoFees = `
create temp table fresh_fees on commit drop as
  select y.school_id, y.id as year_id, gen_random_uuid() as id, x.* from schools s join academic_years y on y.school_id = s.id and y.name = '2026–27',
    (values ('Quarter 1', '2026-04-10'), ('Quarter 2', '2026-07-10'), ('Quarter 3', '2026-10-10'), ('Quarter 4', '2027-01-10')) x (name, due_on)
  where s.code = 'greenfield' and not exists (select from fee_structures f where f.school_id = s.id);
insert into fee_structures (id, school_id, year_id, name, due_on) select id, school_id, year_id, name, due_on::date from fresh_fees;
insert into fee_components (school_id, structure_id, class_id, position, name, amount)
  select f.school_id, f.id, c.id, l.position, l.name, l.amount
  from fresh_fees f join classes c on c.school_id = f.school_id
  cross join lateral (values (0, 'Tuition', 1050000 + c.position * 75000), (1, 'Activities and labs', 120000), (2, 'Transport', 240000)) l (position, name, amount);
`

// seedFees uses the same code as the app, so demo receipts and numbers are real ones.
func seedFees(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, demoFees); err != nil {
		return err
	}
	rows, _ := tx.Query(ctx, `select id, school_id, to_char(due_on::date - 20, 'YYYY-MM-DD') as issued_on from fresh_fees where name <> 'Quarter 4' order by due_on`)
	fresh, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct {
		ID, School uuid.UUID
		IssuedOn   string
	}])
	if err != nil || len(fresh) == 0 {
		return err // it already has fees
	}
	school := fresh[0].School
	var clerk uuid.UUID
	if err := tx.QueryRow(ctx, `select id from users where email = 'accounts@demo.test'`).Scan(&clerk); err != nil {
		return err
	}
	if err := db.SetActor(ctx, tx, db.Actor{UserID: clerk, Action: "seed"}); err != nil {
		return err
	}
	for _, f := range fresh {
		if _, err := fees.Issue(ctx, sqlc.New(tx), school, f.ID, f.IssuedOn); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update fee_structures set issued_at = $2::text::date where id = $1`, f.ID, f.IssuedOn); err != nil {
			return err
		}
	}
	// Nearly everyone has paid the first two quarters, and about half the third. Aarav's third is open, to pay online.
	rows, _ = tx.Query(ctx, `
select i.id, case when h.n % 11 = 0 then b.balance / 200 * 100 else b.balance end as amount,
  (array['upi', 'cash', 'bank_transfer', 'cheque', 'upi'])[1 + h.n % 5] as method,
  to_char(i.due_on - 9 + h.n % (case i.title when 'Quarter 3' then 80 else 24 end), 'YYYY-MM-DD') as received_on, h.n
from invoices i join invoice_balances b on b.id = i.id join students s on s.id = i.student_id
cross join lateral (select abs(hashtext(s.admission_no || i.title)) % 997 as n) h
where i.school_id = $1 and case i.title when 'Quarter 1' then true when 'Quarter 2' then h.n % 12 > 0 else h.n % 9 > 3 and s.name <> 'Aarav Nair' end
order by received_on, i.number`, school)
	paid, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct {
		Invoice  uuid.UUID
		Amount   int64
		Method   string
		Received string
		N        int
	}])
	if err != nil {
		return err
	}
	for _, p := range paid {
		if p.Received > people.Today() {
			continue
		}
		pay := fees.Payment{InvoiceID: p.Invoice, RequestID: uuid.New(), Amount: p.Amount, Method: p.Method, ReceivedOn: p.Received}
		switch p.Method {
		case "upi":
			pay.Reference = fmt.Sprintf("6%011d", p.N*7919)
		case "cheque":
			pay.Reference = fmt.Sprintf("Cheque %06d", 400000+p.N)
		case "bank_transfer":
			pay.Reference = fmt.Sprintf("NEFT N%09d", p.N*104729)
		}
		if _, err := fees.Pay(ctx, tx, school, pay); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `
insert into waivers (school_id, invoice_id, amount, reason, requested_by)
select i.school_id, i.id, 262500, 'Second child in the school: 25% off tuition', $2
from invoices i join invoice_balances b on b.id = i.id join students s on s.id = i.student_id
where i.school_id = $1 and i.title = 'Quarter 3' and b.paid = 0 and s.name <> 'Aarav Nair' order by i.number limit 1`, school, clerk)
	return err
}

// seedAdmissions opens admissions at Greenfield with applications at every step.
func seedAdmissions(ctx context.Context, tx pgx.Tx) error {
	var school, year uuid.UUID
	err := tx.QueryRow(ctx, `
select s.id, y.id from schools s join academic_years y on y.school_id = s.id and y.name = '2026–27'
where s.code = 'greenfield' and not exists (select from admission_applications a where a.school_id = s.id)`).Scan(&school, &year)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := db.SetActor(ctx, tx, db.Actor{Action: "seed"}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update schools set admissions_year_id = $2 where id = $1`, school, year); err != nil {
		return err
	}
	for i, a := range []struct {
		name, gender, guardian, relation, previous string
		class                                      int
		day, status, message, note                 string
	}{
		{"Myra Kulkarni", "female", "Sneha Kulkarni", "mother", "", 1, "2026-02-03", "offered", "Welcome to Greenfield. Please bring the birth certificate when you come.", "Confident reader. Principal met the family."},
		{"Reyansh Bhat", "male", "Girish Bhat", "father", "", 1, "2026-02-04", "offered", "", ""},
		{"Zoya Ansari", "female", "Nadeem Ansari", "father", "Little Steps Preschool", 1, "2026-02-06", "interview", "Please bring the last school's report.", ""},
		{"Advait Hegde", "male", "Pallavi Hegde", "mother", "", 1, "2026-02-09", "review", "", "Asked about the bus from HSR Layout."},
		{"Tanvi Shetty", "female", "Ramesh Shetty", "father", "", 2, "2026-02-10", "interview", "", ""},
		{"Joel Fernandes", "male", "Maria Fernandes", "mother", "St Anne's School", 3, "2026-02-11", "waitlist", "", "Wants the same section as a cousin."},
		{"Aditi Rao", "female", "Vivek Rao", "father", "Vidya Niketan", 5, "2026-02-12", "rejected", "Class 5 is full this year. You are welcome to apply again.", ""},
		{"Harsh Vora", "male", "Bhavna Vora", "mother", "", 1, "2026-02-13", "withdrawn", "", "The family is moving to Pune."},
		{"Leela Menon", "female", "Arun Menon", "father", "", 2, "2026-02-16", "new", "", ""},
		{"Ayaan Qureshi", "male", "Sadia Qureshi", "mother", "Bright Minds School", 4, "2026-02-17", "new", "", ""},
		{"Navya Joseph", "female", "Biju Joseph", "father", "", 1, "2026-02-18", "new", "", ""},
	} {
		var class uuid.UUID
		if err := tx.QueryRow(ctx, `select id from classes where school_id = $1 and position = $2`, school, a.class).Scan(&class); err != nil {
			return err
		}
		id, _, err := admissions.Add(ctx, sqlc.New(tx), school, year, class, people.Applicant{Name: a.name, Gender: a.gender, DateOfBirth: fmt.Sprintf("%d-%02d-14", 2020-a.class, 1+i%12),
			Guardian: a.guardian, Relation: a.relation, PreviousSchool: a.previous, Phone: fmt.Sprintf("+9198451%05d", 20413+i*3571)}, i%4 != 3)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update admission_applications set created_at = $2::text::date + time '05:40', status = $3::text,
  interview_at = case $3::text when 'interview' then timestamptz '2026-03-02 10:30+05:30' + $4::int * interval '20 minutes' end, offer_until = case $3::text when 'offered' then date '2026-03-31' end where id = $1`,
			id, a.day, a.status, i); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update admission_events set created_at = $2::text::date + time '05:40' where application_id = $1`, id, a.day); err != nil {
			return err
		}
		if a.status == "new" {
			continue
		}
		if _, err := tx.Exec(ctx, `insert into admission_events (school_id, application_id, status, message, note, created_by, created_at)
  select $1, $2, $3, $4, $5, id, $6::text::date + 2 + time '06:15' from users where email = 'principal@demo.test'`, school, id, a.status, a.message, a.note, a.day); err != nil {
			return err
		}
	}
	return nil
}

// seedPayroll pays Greenfield's staff from April to the month before last, and leaves last month waiting for the admin.
func seedPayroll(ctx context.Context, tx pgx.Tx) error {
	var school, clerk, admin uuid.UUID
	err := tx.QueryRow(ctx, `
select s.id, (select id from users where email = 'accounts@demo.test'), (select id from users where email = 'admin@demo.test') from schools s
where s.code = 'greenfield' and not exists (select from salary_structures k where k.school_id = s.id)`).Scan(&school, &clerk, &admin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// Payroll works on "everyone at this school", so it must run as the app does, seeing one school.
	if err := db.EnterSchool(ctx, tx, school); err != nil {
		return err
	}
	q := sqlc.New(tx)
	as := func(user uuid.UUID) error { return db.SetActor(ctx, tx, db.Actor{UserID: user, Action: "seed"}) }
	basic := map[string]int64{"E001": 34000, "E002": 62000, "E003": 48000, "E004": 31000, "E005": 27000, "E006": 16500, "E007": 33500, "E008": 32000}
	staff, err := q.ListSalaries(ctx, people.Today())
	if err != nil {
		return err
	}
	for _, m := range staff {
		b := basic[m.EmployeeNo] * 100
		if b == 0 {
			continue
		}
		who := clerk
		if m.EmployeeNo == "E005" {
			who = admin // nobody sets their own pay
		}
		if err := as(who); err != nil {
			return err
		}
		if err := payroll.SetSalary(ctx, q, school, m.ID, payroll.Salary{Since: "2026-04", Lines: []payroll.PayLine{
			{Kind: "earning", Name: "Basic pay", Amount: b}, {Kind: "earning", Name: "House rent allowance", Amount: b * 2 / 5}, {Kind: "earning", Name: "Travel allowance", Amount: 160000},
			{Kind: "deduction", Name: "Provident fund", Amount: min(b, 1500000) * 12 / 100}, {Kind: "deduction", Name: "Professional tax", Amount: 20000}}}); err != nil {
			return err
		}
	}
	today, err := time.Parse(time.DateOnly, people.Today())
	if err != nil {
		return err
	}
	last := time.Date(today.Year(), today.Month()-1, 1, 0, 0, 0, 0, time.UTC)
	for m := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC); !m.After(last); m = m.AddDate(0, 1, 0) {
		if err := as(clerk); err != nil {
			return err
		}
		run, err := payroll.Start(ctx, q, school, m.Format("2006-01"))
		if err != nil {
			return err
		}
		if err := payroll.Submit(ctx, q, run); err != nil {
			return err
		}
		if m.Equal(last) {
			break
		}
		if err := as(admin); err != nil {
			return err
		}
		if err := payroll.Approve(ctx, q, school, admin, run); err != nil {
			return err
		}
		if err := q.SetRunPaid(ctx, sqlc.SetRunPaidParams{ID: run, PaidOn: m.AddDate(0, 1, 0).Format(time.DateOnly)}); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `reset role`)
	return err
}

// seedFacilities gives Greenfield a library, three bus routes and two hostels. Joseph Paul is the librarian.
func seedFacilities(ctx context.Context, tx pgx.Tx) error {
	var school, admin uuid.UUID
	err := tx.QueryRow(ctx, `
select s.id, (select id from users where email = 'admin@demo.test') from schools s
where s.code = 'greenfield' and not exists (select from books b where b.school_id = s.id)`).Scan(&school, &admin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := db.SetActor(ctx, tx, db.Actor{UserID: admin, Action: "seed"}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update memberships set duties = '{library}' where school_id = $1 and user_id = (select id from users where email = 'staff@demo.test')`, school); err != nil {
		return err
	}
	if err := db.EnterSchool(ctx, tx, school); err != nil {
		return err
	}
	q := sqlc.New(tx)
	for _, b := range []struct {
		title, author, category, shelf string
		copies                         int
	}{
		{"Malgudi Days", "R. K. Narayan", "Stories", "A1", 4},
		{"Swami and Friends", "R. K. Narayan", "Stories", "A1", 3},
		{"The Blue Umbrella", "Ruskin Bond", "Stories", "A2", 5},
		{"Grandfather's Private Zoo", "Ruskin Bond", "Stories", "A2", 2},
		{"The Jungle Book", "Rudyard Kipling", "Stories", "A2", 3},
		{"Panchatantra Tales", "Vishnu Sharma", "Stories", "A3", 6},
		{"Tenali Raman Stories", "", "Stories", "A3", 3},
		{"Grandma's Bag of Stories", "Sudha Murty", "Stories", "A4", 4},
		{"The Magic Drum", "Sudha Murty", "Stories", "A4", 2},
		{"Charlotte's Web", "E. B. White", "Stories", "A5", 2},
		{"Matilda", "Roald Dahl", "Stories", "A5", 3},
		{"Wings of Fire", "A. P. J. Abdul Kalam", "Lives", "B1", 3},
		{"My Experiments with Truth", "M. K. Gandhi", "Lives", "B1", 2},
		{"The Diary of a Young Girl", "Anne Frank", "Lives", "B1", 2},
		{"Discovery of India", "Jawaharlal Nehru", "History", "B2", 1},
		{"Birds of India", "Salim Ali", "Science", "C1", 2},
		{"First Book of Space", "", "Science", "C1", 3},
		{"Simple Experiments at Home", "", "Science", "C2", 4},
		{"Figuring", "Shakuntala Devi", "Mathematics", "C3", 2},
		{"Puzzles to Puzzle You", "Shakuntala Devi", "Mathematics", "C3", 3},
		{"Children's Illustrated Dictionary", "", "Reference", "R1", 2},
		{"Atlas for Young Readers", "", "Reference", "R1", 2},
	} {
		id, err := q.CreateBook(ctx, sqlc.CreateBookParams{SchoolID: school, Title: b.title, Author: b.author, Category: b.category, Shelf: b.shelf})
		if err != nil {
			return err
		}
		if err := library.AddCopies(ctx, q, school, id, library.NewCopies{Count: b.copies}); err != nil {
			return err
		}
	}
	// One copy each: some back, some still out, a few late. Aarav Nair has two, and one of them is late.
	if _, err := tx.Exec(ctx, `
with copy as (select id, row_number() over (order by md5(number)) as n from book_copies),
  reader as (select id, row_number() over (order by name <> 'Aarav Nair', md5(admission_no)) as n from students where left_on is null)
insert into loans (school_id, copy_id, student_id, lent_on, due_on, returned_on)
select $1, c.id, r.id, d.lent, d.lent + 14, case when c.n > 14 then d.lent + 5 + (c.n % 8)::int end
from copy c join reader r on r.n = case when c.n <= 2 then 1 else c.n end
cross join lateral (select $2::text::date - case when c.n in (1, 5, 9) then 14 + c.n::int when c.n <= 14 then c.n::int % 11 else 20 + c.n::int end as lent) d
where c.n <= 34`, school, people.Today()); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
insert into loans (school_id, copy_id, employee_id, lent_on, due_on)
select $1, (select id from book_copies k where not exists (select from loans l where l.copy_id = k.id) order by number limit 1), id, $2::text::date - 3, $2::text::date + 11 from employees where employee_no = 'E004'`, school, people.Today()); err != nil {
		return err
	}

	since := min(people.Today(), "2026-04-06")
	students := func(where string) (ids []uuid.UUID, err error) {
		rows, err := tx.Query(ctx, `select id from students where left_on is null and `+where+` order by name <> 'Aarav Nair', md5(admission_no)`)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	}
	riders, err := students("true")
	if err != nil {
		return err
	}
	next := 0
	for _, r := range []struct {
		facilities.RouteInput
		riders int
	}{
		{facilities.RouteInput{Name: "Route 1, Koramangala", Vehicle: "KA 01 AB 4021", Seats: 32, Driver: "Ravi Gowda", DriverPhone: "9845030011", Stops: []facilities.StopInput{
			{Name: "Sony World Signal", Pickup: "07:20", Dropoff: "15:55"}, {Name: "Jyoti Nivas College", Pickup: "07:30", Dropoff: "15:45"}, {Name: "Forum Mall", Pickup: "07:40", Dropoff: "15:35"}}}, 11},
		{facilities.RouteInput{Name: "Route 2, HSR Layout", Vehicle: "KA 01 AC 7714", Seats: 26, Driver: "Salim Pasha", DriverPhone: "9845030012", Stops: []facilities.StopInput{
			{Name: "Agara Lake", Pickup: "07:15", Dropoff: "16:00"}, {Name: "BDA Complex", Pickup: "07:25", Dropoff: "15:50"}, {Name: "27th Main", Pickup: "07:35", Dropoff: "15:40"}, {Name: "Silk Board", Pickup: "07:45", Dropoff: "15:30"}}}, 9},
		{facilities.RouteInput{Name: "Route 3, Jayanagar", Vehicle: "KA 05 MH 1186", Seats: 6, Driver: "Prakash Naik", DriverPhone: "9845030013", Stops: []facilities.StopInput{
			{Name: "4th Block", Pickup: "07:30", Dropoff: "15:50"}, {Name: "South End Circle", Pickup: "07:40", Dropoff: "15:40"}}}, 6},
	} {
		id, err := facilities.AddRoute(ctx, q, school, r.RouteInput)
		if err != nil {
			return err
		}
		stops, err := q.ListStops(ctx, id)
		if err != nil {
			return err
		}
		for i := range r.riders {
			if _, err := facilities.SetRide(ctx, q, school, riders[next], stops[i%len(stops)].ID, since); err != nil {
				return err
			}
			next++
		}
	}
	for _, h := range []struct {
		name, kind, warden, phone, gender string
		people                            int
	}{{"Kaveri House", "girls", "Shanta Rao", "+919845030021", "female", 7}, {"Tunga House", "boys", "Mohan Das", "+919845030022", "male", 5}} {
		id, err := q.CreateHostel(ctx, sqlc.CreateHostelParams{SchoolID: school, Name: h.name, Kind: h.kind, Warden: h.warden, WardenPhone: h.phone})
		if err != nil {
			return err
		}
		if err := facilities.AddRooms(ctx, q, school, id, facilities.NewRooms{Names: []string{"101", "102", "103", "201", "202"}, Beds: 3}); err != nil {
			return err
		}
		rooms, err := q.ListRooms(ctx, id)
		if err != nil {
			return err
		}
		// Hostel students don't also need the bus.
		ids, err := students("gender = '" + h.gender + "' and not exists (select from route_assignments a where a.student_id = students.id)")
		if err != nil {
			return err
		}
		for i, s := range ids[:min(h.people, len(ids))] {
			if _, err := facilities.MoveIn(ctx, q, school, s, rooms[i/3].ID, since); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(ctx, `reset role`)
	return err
}
