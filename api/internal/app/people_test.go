package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/jobs"
)

type obj = map[string]any

func one[T any](t *testing.T, sql string, args ...any) (v T) {
	t.Helper()
	if err := owner.QueryRow(t.Context(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return v
}

// openInvitation does what the worker does, and returns the token from the email.
func openInvitation(t *testing.T, email string) string {
	t.Helper()
	var id, school uuid.UUID
	if err := owner.QueryRow(t.Context(), `select id, school_id from invitations where email = $1 and accepted_at is null`, email).Scan(&id, &school); err != nil {
		t.Fatalf("no invitation for %s: %v", email, err)
	}
	if n := one[int](t, `select count(*) from river_job where kind = 'invitation' and args ->> 'invitation_id' = $1`, id.String()); n == 0 {
		t.Fatalf("no email queued for %s", email)
	}
	token, expires := "test-"+uuid.NewString(), time.Now().Add(time.Hour)
	check(db.WithTenant(t.Context(), pool, school, db.Actor{Action: "test"}, func(tx pgx.Tx) error {
		_, err := sqlc.New(tx).SetInvitationToken(t.Context(), sqlc.SetInvitationTokenParams{ID: id, TokenHash: access.HashToken(token), ExpiresAt: &expires})
		return err
	}))
	return token
}

// A school goes from applying to being fully set up, using only the API.
func TestNewSchool(t *testing.T) {
	visitor, boss := &client{t: t}, signIn(t, "owner")
	form := obj{"schoolName": "Sunrise Academy", "city": "Pune", "state": "Maharashtra", "contactName": "Asha Kulkarni", "email": "Asha@sunrise.test", "phone": "12345"}
	visitor.want(422, "POST", "/school-applications", form, nil)
	form["phone"] = "098220 12345"
	visitor.want(204, "POST", "/school-applications", form, nil)

	var apps []struct{ ID, Email, Phone, Status string }
	signIn(t, "admin").want(403, "GET", "/platform/applications", nil, nil)
	boss.want(200, "GET", "/platform/applications", nil, &apps)
	if len(apps) != 1 || apps[0].Email != "asha@sunrise.test" || apps[0].Phone != "+919822012345" {
		t.Fatalf("applications: %+v", apps)
	}
	approve := "/platform/applications/" + apps[0].ID + "/approve"
	boss.want(409, "POST", approve, obj{"code": "greenfield"}, nil) // taken; nothing is half done
	boss.want(204, "POST", approve, obj{"code": "sunrise"}, nil)
	boss.want(404, "POST", approve, obj{"code": "sunrise-2"}, nil) // already decided

	token := openInvitation(t, "asha@sunrise.test")
	var info struct {
		Email, School, Role string
		HasAccount          bool
	}
	visitor.want(400, "POST", "/auth/invitation", obj{"token": "wrong"}, nil)
	visitor.want(200, "POST", "/auth/invitation", obj{"token": token}, &info)
	if info.School != "Sunrise Academy" || info.Role != "school_admin" || info.HasAccount {
		t.Fatalf("invitation: %+v", info)
	}
	accept := obj{"token": token, "name": "Asha Kulkarni", "password": "short"}
	visitor.want(422, "POST", "/auth/invitation/accept", accept, nil)
	accept["password"] = "a-long-password"
	visitor.want(204, "POST", "/auth/invitation/accept", accept, nil)
	visitor.want(400, "POST", "/auth/invitation/accept", accept, nil)

	asha := &client{t: t}
	asha.want(204, "POST", "/auth/login", creds("asha@sunrise.test", "a-long-password"), nil)
	asha.want(204, "PUT", "/school", obj{"name": "Sunrise Academy", "colours": "rust", "phone": "", "email": "", "address": "", "city": "Pune", "state": "Maharashtra", "pin": "411001", "attendanceMode": "day"}, nil)
	asha.want(422, "PUT", "/school", obj{"name": "Sunrise Academy", "colours": "rust", "phone": "", "email": "", "address": "", "city": "", "state": "", "pin": "011001", "attendanceMode": "day"}, nil)

	var year, class, section, employee, student struct{ ID string }
	asha.want(201, "POST", "/academic-years", obj{"name": "2026–27", "startsOn": "2026-04-01", "endsOn": "2027-03-31"}, &year)
	asha.want(201, "POST", "/classes", obj{"name": "5"}, &class)
	asha.want(409, "POST", "/classes", obj{"name": "5"}, nil)
	asha.want(201, "POST", "/sections", obj{"yearId": year.ID, "classId": class.ID, "name": "A", "capacity": 1}, &section)
	asha.want(409, "DELETE", "/classes/"+class.ID, nil, nil) // still has a section
	asha.want(201, "POST", "/employees", obj{"employeeNo": "1", "name": "Ravi", "kind": "teacher", "jobTitle": "", "phone": "9822012346", "email": "ravi@sunrise.test", "joinedOn": "2026-01-05", "leftOn": ""}, &employee)
	asha.want(204, "PUT", "/sections/"+section.ID+"/teachers", obj{"employeeId": employee.ID}, nil)
	child := obj{"admissionNo": "1", "name": "Meera", "dateOfBirth": "2016-05-01", "gender": "female", "address": "", "admittedOn": "2026-04-02", "leftOn": "", "sectionId": section.ID}
	asha.want(201, "POST", "/students", child, &student)
	child["admissionNo"] = "2"
	asha.want(409, "POST", "/students", child, nil) // full, and the student isn't left behind
	if n := one[int](t, `select count(*) from students s join schools c on c.id = s.school_id where c.code = 'sunrise'`); n != 1 {
		t.Errorf("%d students after a refused one, want 1", n)
	}

	// Links to another school's records are refused.
	theirs := one[string](t, `select s.id::text from sections s where school_id = $1 limit 1`, green)
	asha.want(404, "PUT", "/students/"+student.ID+"/section", obj{"sectionId": theirs}, nil)
	asha.want(404, "GET", "/sections/"+theirs, nil, nil)
	asha.want(409, "PUT", "/sections/"+section.ID+"/teachers", obj{"employeeId": one[string](t, `select id::text from employees where school_id = $1 limit 1`, green)}, nil)

	// The only admin can't lock everyone out.
	var members []struct{ ID string }
	asha.want(200, "GET", "/members", nil, &members)
	asha.want(409, "DELETE", "/members/"+members[0].ID, nil, nil)
	asha.want(200, "GET", "/members", nil, nil)

	school := one[string](t, `select id::text from schools where code = 'sunrise'`)
	boss.want(204, "PUT", "/platform/schools/"+school+"/status", obj{"status": "suspended"}, nil)
	asha.want(403, "GET", "/students", nil, nil)
}

func TestWhoSeesWhichStudents(t *testing.T) {
	type page struct {
		Total    int
		Students []struct{ ID, Name string }
	}
	list := func(c *client, query string) (p page) { c.want(200, "GET", "/students"+query, nil, &p); return }

	if n := list(signIn(t, "accounts"), "").Total; n < 61 {
		t.Errorf("accountant sees %d students, want the whole school", n)
	}
	teacher := signIn(t, "teacher")
	class := one[int](t, `select count(*) from enrollments e join teaching_assignments a on a.section_id = e.section_id and a.subject_id is null where e.school_id = $1`, green)
	if n := list(teacher, "").Total; n != class || n == 0 {
		t.Errorf("teacher sees %d students, want their class of %d", n, class)
	}
	other := one[string](t, `select e.student_id::text from enrollments e where e.school_id = $1 and not exists (select from teaching_assignments a where a.section_id = e.section_id) limit 1`, green)
	teacher.want(404, "GET", "/students/"+other, nil, nil)
	details := obj{"admissionNo": "1", "name": "Changed", "dateOfBirth": "2016-05-01", "gender": "female", "address": "", "admittedOn": "2026-04-02", "leftOn": ""}
	teacher.want(403, "PUT", "/students/"+other, details, nil)
	signIn(t, "admin2").want(404, "PUT", "/students/"+other, details, nil)
	signIn(t, "admin2").want(404, "GET", "/students/"+other, nil, nil) // another school

	parent := signIn(t, "parent")
	for school, child := range map[uuid.UUID]string{green: "Aarav Nair", mary: "Diya Nair"} {
		parent.want(204, "PUT", "/auth/school", obj{"schoolId": school}, nil)
		if p := list(parent, ""); p.Total != 1 || p.Students[0].Name != child {
			t.Errorf("parent sees %+v, want only %s", p, child)
		}
	}
	parent.want(403, "GET", "/classes", nil, nil)

	var staff struct{ Total int }
	teacher.want(200, "GET", "/employees", nil, &staff)
	if staff.Total != 1 {
		t.Errorf("teacher sees %d staff records, want only their own", staff.Total)
	}
	signIn(t, "vice").want(403, "POST", "/employees/import", obj{"csv": ""}, nil)
	signIn(t, "principal").want(403, "PUT", "/school", obj{"name": "x", "colours": "rust", "phone": "", "email": "", "address": "", "city": "", "state": "", "pin": "", "attendanceMode": "day"}, nil)
}

func TestLastSeatGoesToOneStudent(t *testing.T) {
	admin := signIn(t, "admin")
	class, year := one[string](t, `select id::text from classes where school_id = $1 and name = '1'`, green), one[string](t, `select id::text from academic_years where school_id = $1 and name = '2026–27'`, green)
	var section struct{ ID string }
	admin.want(201, "POST", "/sections", obj{"yearId": year, "classId": class, "name": "Race", "capacity": 3}, &section)
	rows := must(owner.Query(t.Context(), `select id::text from students where school_id = $1 and name <> 'Aarav Nair' and admission_no like 'G-300%' limit 8`, green))
	students := must(pgx.CollectRows(rows, pgx.RowTo[string]))
	if len(students) != 8 {
		t.Fatalf("%d students", len(students))
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := map[int]int{}
	for _, s := range students {
		wg.Go(func() {
			c := client{t: t, cookie: admin.cookie}
			code := c.do("PUT", "/students/"+s+"/section", obj{"sectionId": section.ID}, nil)
			mu.Lock()
			got[code]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if got[204] != 3 || got[409] != 5 {
		t.Errorf("got %v, want 3 placed and 5 refused", got)
	}
	admin.want(409, "PUT", "/sections/"+section.ID, obj{"name": "Race", "capacity": 2}, nil)

	// Someone who left frees a seat, and can't come back once it is taken.
	gone := one[string](t, `select student_id::text from enrollments where section_id = $1 limit 1`, section.ID)
	var s obj
	admin.want(200, "GET", "/students/"+gone, nil, &s)
	details := obj{}
	for _, k := range []string{"admissionNo", "name", "dateOfBirth", "gender", "address", "admittedOn", "leftOn"} {
		details[k] = s[k]
	}
	details["leftOn"] = "2026-01-10"
	admin.want(204, "PUT", "/students/"+gone, details, nil)
	waiting := one[string](t, `select id::text from students s where id::text = any ($1) and not exists (select from enrollments e where e.student_id = s.id and e.section_id = $2) limit 1`, students, section.ID)
	admin.want(204, "PUT", "/students/"+waiting+"/section", obj{"sectionId": section.ID}, nil)
	details["leftOn"] = ""
	admin.want(409, "PUT", "/students/"+gone, details, nil)
}

func TestImportStudents(t *testing.T) {
	admin := signIn(t, "admin")
	year := one[string](t, `select id::text from academic_years where school_id = $1 and name = '2026–27'`, green)
	type result struct {
		Added  int
		Errors []struct {
			Line    int
			Message string
		}
	}
	load := func(csv string) (r result) {
		t.Helper()
		admin.want(200, "POST", "/students/import", obj{"yearId": year, "csv": csv}, &r)
		return
	}
	count := func() int { return one[int](t, `select count(*) from students where school_id = $1`, green) }
	before := count()
	const head = "\uFEFFAdmission No,Name,Date of birth,Gender,Admitted on,Class,Section,Guardian name,Guardian phone,Relation\r\n"

	bad := load(head +
		"I-1,Good Child,25/06/2016,F,01/06/2023,2,a,Rekha,98450 11111,Mother\r\n" +
		"I-1,Same Number,25/06/2016,F,01/06/2023,2,A,,,\r\n" +
		"G-1001,Taken Number,25/06/2016,F,01/06/2023,2,A,,,\r\n" +
		"I-4,\"Bad, Dates\",06/25/2016,F,01/06/2023,2,A,,,\r\n" +
		"I-5,No Such Class,25/06/2016,F,01/06/2023,9,Z,Rekha,12345,Aunt\r\n,,,,,,,,,\r\n")
	var text strings.Builder
	for _, e := range bad.Errors {
		fmt.Fprintf(&text, "%d %s\n", e.Line, e.Message)
	}
	want := "3 Admission no I-1 is also on line 2.\n4 Admission no g-1001 is already used in your school.\n5 Date of birth must be a date, such as 25/06/2015.\n" +
		"6 Class “9 Z” doesn't match a section in this year.\n6 Guardian phone must be a 10-digit Indian mobile number.\n6 Guardian relation must be mother, father or guardian.\n"
	if text.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", text.String(), want)
	}
	if bad.Added != 0 || count() != before {
		t.Error("a file with mistakes was partly saved")
	}

	good := load(head + "I-1,Asha Rao,25/06/2016,F,01/06/2023,2,A,Rekha Rao,98450 11111,Mother\nI-2,Vik Rao,2018-01-02,boy,01/06/2024,,,rekha rao,+91 98450-11111,\n")
	if good.Added != 2 || len(good.Errors) != 0 || count() != before+2 {
		t.Errorf("import: %+v", good)
	}
	if n := one[int](t, `select count(*) from student_guardians l join guardians g on g.id = l.guardian_id where g.name = 'Rekha Rao'`); n != 2 {
		t.Errorf("brother and sister share %d guardian links, want 2 to one person", n)
	}
	if dob := one[string](t, `select date_of_birth::text from students where admission_no = 'I-1'`); dob != "2016-06-25" {
		t.Errorf("date of birth is %s", dob)
	}

	var many strings.Builder
	many.WriteString(head)
	for i := range 40 {
		fmt.Fprintf(&many, "F-%d,Child,25/06/2016,F,01/06/2023,2,B,,,\n", i)
	}
	if r := load(many.String()); len(r.Errors) != 1 || !strings.Contains(r.Errors[0].Message, "free seats") {
		t.Errorf("overfull import: %+v", r)
	}
	admin.want(422, "POST", "/students/import", obj{"yearId": year, "csv": "Name\nX\n"}, nil)
	signIn(t, "teacher").want(403, "POST", "/students/import", obj{"yearId": year, "csv": head}, nil)

	var staff result
	admin.want(200, "POST", "/employees/import", obj{"csv": "Employee no,Name,Kind,Joined on\nX1,Nita,Teacher,1/6/2024\n"}, &staff)
	if staff.Added != 1 {
		t.Errorf("staff import: %+v", staff)
	}
}

func TestStaffAccess(t *testing.T) {
	admin, visitor := signIn(t, "admin"), &client{t: t}
	person := obj{"employeeNo": "T-9", "name": "Nadia Ali", "kind": "teacher", "jobTitle": "", "phone": "", "email": "", "joinedOn": "2026-01-05", "leftOn": ""}
	var e struct{ ID string }
	admin.want(201, "POST", "/employees", person, &e)
	path, invite := "/employees/"+e.ID, "/employees/"+e.ID+"/invitation"
	admin.want(409, "POST", invite, obj{"role": "teacher"}, nil) // no email yet
	admin.want(422, "POST", invite, obj{"role": "owner"}, nil)
	person["email"] = "typo@demo.test"
	admin.want(204, "PUT", path, person, nil)
	signIn(t, "principal").want(403, "POST", invite, obj{"role": "school_admin"}, nil)
	admin.want(204, "POST", invite, obj{"role": "teacher"}, nil)
	stale := openInvitation(t, "typo@demo.test")

	// Correcting the email kills the link that went to the wrong person.
	person["email"] = "nadia@demo.test"
	admin.want(204, "PUT", path, person, nil)
	visitor.want(400, "POST", "/auth/invitation", obj{"token": stale}, nil)

	admin.want(204, "POST", invite, obj{"role": "teacher"}, nil)
	visitor.want(204, "POST", "/auth/invitation/accept", obj{"token": openInvitation(t, "nadia@demo.test"), "name": "Nadia Ali", "password": DemoPassword}, nil)
	nadia := signIn(t, "nadia")
	nadia.want(200, "GET", path, nil, nil)

	person["leftOn"] = "2026-02-01"
	admin.want(204, "PUT", path, person, nil)
	nadia.want(403, "GET", path, nil, nil) // access ends at once

	// A principal may record that staff left, but not remove an admin that way. The last admin can't leave at all.
	kavita := one[string](t, `select id::text from employees where name = 'Kavita Menon'`)
	leaving := obj{"employeeNo": "E001", "name": "Kavita Menon", "kind": "staff", "jobTitle": "", "phone": "", "email": "admin@demo.test", "joinedOn": "2022-06-01", "leftOn": "2026-02-01"}
	signIn(t, "principal").want(403, "PUT", "/employees/"+kavita, leaving, nil)
	admin.want(409, "PUT", "/employees/"+kavita, leaving, nil)
	admin.want(200, "GET", "/members", nil, nil)

	// Someone with an account joins without choosing a new password.
	guardian := one[string](t, `select id::text from guardians where school_id = $1 and name <> 'Sunita Nair' limit 1`, green)
	admin.want(409, "POST", "/guardians/"+guardian+"/invitation", nil, nil)
	must(owner.Exec(t.Context(), `update guardians set email = 'accounts@demo.test' where id = $1`, guardian))
	admin.want(204, "POST", "/guardians/"+guardian+"/invitation", nil, nil)
	visitor.want(204, "POST", "/auth/invitation/accept", obj{"token": openInvitation(t, "accounts@demo.test")}, nil)
	if n := one[int](t, `select count(*) from memberships m join users u on u.id = m.user_id where u.email = 'accounts@demo.test' and m.school_id = $1`, green); n != 2 {
		t.Errorf("%d roles, want accountant and parent", n)
	}
}

func TestWorkerSendsInvitation(t *testing.T) {
	ctx := t.Context()
	var id uuid.UUID
	check(owner.QueryRow(ctx, `insert into invitations (school_id, email, role) values ($1, 'worker@demo.test', 'staff') returning id`, green).Scan(&id))
	worker := must(jobs.NewWorker(pool, cfg))
	check(worker.Start(ctx))
	defer worker.Stop(context.Background())
	must(worker.Insert(ctx, jobs.Invitation{SchoolID: green, InvitationID: id}, nil))
	for range 100 {
		if one[bool](t, `select token_hash is not null and expires_at > now() + interval '6 days' from invitations where id = $1`, id) {
			if n := one[int](t, `select count(*) from audit_logs where table_name = 'invitations' and new_row ->> 'token_hash' like '\x%'`); n != 0 {
				t.Error("the audit log holds an invitation token's hash")
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("the invitation was not sent within 10 seconds")
}

// A file as another program might export it: different headings, order, separators and class names.
func TestImportFromOlderSoftware(t *testing.T) {
	admin := signIn(t, "admin")
	year := one[string](t, `select id::text from academic_years where school_id = $1 and name = '2026–27'`, green)
	fiveB := one[string](t, `select s.id::text from sections s join classes c on c.id = s.class_id where s.school_id = $1 and c.name = '5' and s.name = 'B'`, green)
	const old = "Sr;ADM NO.;First Name;Surname;D.O.B;Sex;Std/Sec;Date of Admission;Father's Name;Mother's Name;Mobile No;Home Tel\n" +
		"1;OLD-1;Neel;Verma;25-Jun-16;M;V-B;2022-06-01 00:00:00;Ajay Verma;Pooja Verma;9845055555;080 222\n" +
		"2;OLD-2;Tia;Das;3/9/2016;F;Std 5 (B);1/6/2022;Ajay Das;;;\n" +
		"3;OLD-3;Om;Das;3/9/2017;M;Rose;1/6/2022;Ajay Das;;;\n"

	type preview struct {
		People  int
		Columns []struct {
			Heading, Field string
			Examples       []string
		}
		Classes []struct {
			Value     string
			Matched   bool
			SectionID string
		}
	}
	guess := func(c *client, year string) (columns []string, p preview) {
		t.Helper()
		c.want(200, "POST", "/students/import/preview", obj{"csv": old, "yearId": year}, &p)
		for _, x := range p.Columns {
			columns = append(columns, x.Field)
		}
		return
	}
	columns, p := guess(admin, year)
	want := " admissionNo name lastName dateOfBirth gender  admittedOn fatherName motherName guardianPhone "
	if got := strings.Join(columns, " "); got != want || p.People != 3 || p.Columns[4].Examples[0] != "25-Jun-16" {
		t.Fatalf("guessed %q, want %q; %+v", got, want, p)
	}

	columns[6] = "class"
	admin.want(200, "POST", "/students/import/preview", obj{"csv": old, "yearId": year, "columns": columns}, &p)
	if len(p.Classes) != 3 || p.Classes[0].Value != "Rose" || p.Classes[0].Matched || p.Classes[1].SectionID != fiveB || p.Classes[2].SectionID != fiveB {
		t.Fatalf("classes: %+v", p.Classes)
	}
	for name, bad := range map[string][]string{
		"too few columns": columns[1:], "a field twice": append(append([]string{}, columns[:11]...), "name"),
		"an unknown field": append(append([]string{}, columns[:11]...), "password"), "no name": append([]string{"", "admissionNo", ""}, columns[3:]...),
	} {
		if got := admin.do("POST", "/students/import", obj{"csv": old, "yearId": year, "columns": bad}, nil); got != 422 {
			t.Errorf("%s: got %d, want 422", name, got)
		}
	}
	theirs := one[string](t, `select id::text from sections where school_id = $1 limit 1`, mary)
	admin.want(422, "POST", "/students/import", obj{"csv": old, "yearId": year, "columns": columns, "classes": []obj{{"value": "Rose", "sectionId": theirs}}}, nil)

	// An unmatched class stops the file, but the matches are remembered for the next try.
	var r struct {
		Added  int
		Errors []struct{ Message string }
	}
	admin.want(200, "POST", "/students/import", obj{"csv": old, "yearId": year, "columns": columns}, &r)
	if r.Added != 0 || len(r.Errors) != 1 || r.Errors[0].Message != "Class “Rose” doesn't match a section in this year." {
		t.Fatalf("import: %+v", r)
	}
	if again, _ := guess(admin, year); again[6] != "class" {
		t.Errorf("the matched column was forgotten: %q", again)
	}
	other := one[string](t, `select id::text from academic_years where school_id = $1 and name = '2026–27'`, mary)
	if theirs, _ := guess(signIn(t, "admin2"), other); theirs[6] != "" {
		t.Error("one school's matches reached another school")
	}

	admin.want(200, "POST", "/students/import", obj{"csv": old, "yearId": year, "classes": []obj{{"value": "Rose"}}}, &r)
	if r.Added != 3 {
		t.Fatalf("import: %+v", r)
	}
	rows := must(owner.Query(t.Context(), `
select s.name || ', ' || s.date_of_birth || ', ' || coalesce(c.name || x.name, 'no class') || ', ' || string_agg(l.relation || ' ' || g.name || ' ' || g.phone, ' & ' order by l.relation)
from students s join student_guardians l on l.student_id = s.id join guardians g on g.id = l.guardian_id
left join enrollments e on e.student_id = s.id left join sections x on x.id = e.section_id left join classes c on c.id = x.class_id
where s.admission_no like 'OLD-%' group by s.id, c.name, x.name order by s.admission_no`))
	got := strings.Join(must(pgx.CollectRows(rows, pgx.RowTo[string])), "\n")
	if want := "Neel Verma, 2016-06-25, 5B, father Ajay Verma +919845055555 & mother Pooja Verma +919845055555\n" +
		"Tia Das, 2016-09-03, 5B, father Ajay Das \nOm Das, 2017-09-03, no class, father Ajay Das "; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if n := one[int](t, `select count(*) from guardians where name = 'Ajay Das'`); n != 2 {
		t.Errorf("%d people called Ajay Das, want 2: with no phone they may be different people", n)
	}
	signIn(t, "teacher").want(403, "POST", "/students/import/preview", obj{"csv": old, "yearId": year}, nil)
}
