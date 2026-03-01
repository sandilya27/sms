package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/jobs"
	"github.com/sandilya27/sms/api/internal/people"
)

const monday = "2026-06-15"

func section(t *testing.T, school uuid.UUID, class, name string) string {
	t.Helper()
	return one[string](t, `select s.id::text from sections s join classes c on c.id = s.class_id where s.school_id = $1 and c.name = $2 and s.name = $3`, school, class, name)
}

type student struct {
	ID, Name, Status string
	OnLeave          bool
}

func register(c *client, path string) (r struct {
	TakenBy  string
	Students []student
}) {
	c.t.Helper()
	c.want(200, "GET", path, nil, &r)
	return
}

// marks gives everyone "present" except the people named.
func marks(list []student, except map[string]string) obj {
	out := []obj{}
	for _, s := range list {
		status := "present"
		if e, ok := except[s.Name]; ok {
			status = e
		}
		out = append(out, obj{"id": s.ID, "status": status})
	}
	return obj{"marks": out}
}

func unread(c *client) string {
	c.t.Helper()
	var all []struct {
		Title string
		Read  bool
	}
	c.want(200, "GET", "/notifications", nil, &all)
	out := []string{}
	for _, n := range all {
		if !n.Read {
			out = append(out, n.Title)
		}
	}
	return strings.Join(out, "\n")
}

func parentOf(t *testing.T, school uuid.UUID) *client {
	c := signIn(t, "parent")
	c.want(204, "PUT", "/auth/school", obj{"schoolId": school}, nil)
	return c
}

func setMode(t *testing.T, mode string) {
	t.Helper()
	admin, s := signIn(t, "admin"), obj{}
	admin.want(200, "GET", "/school", nil, &s)
	delete(s, "$schema")
	s["attendanceMode"] = mode
	admin.want(204, "PUT", "/school", s, nil)
}

func TestTimetableAndCover(t *testing.T) {
	admin := signIn(t, "admin2") // St. Mary's starts with no periods
	add := func(status int, name, from, to string) string {
		t.Helper()
		var p struct{ ID string }
		admin.want(status, "POST", "/periods", obj{"name": name, "startsAt": from, "endsAt": to}, &p)
		return p.ID
	}
	first, second := add(201, "First", "09:00", "09:40"), add(201, "Second", "09:40", "10:20") // touching is fine
	add(409, "Overlap", "09:30", "09:50")
	add(422, "Backwards", "12:00", "11:00")
	add(422, "Nonsense", "25:00", "26:00")

	a, b := section(t, mary, "5", "A"), section(t, mary, "5", "B")
	anil := one[string](t, `select id::text from employees where school_id = $1 and employee_no = 'E002'`, mary)
	var hired struct{ ID string }
	admin.want(201, "POST", "/employees", obj{"employeeNo": "T9", "name": "Rosa Pinto", "kind": "teacher", "jobTitle": "", "phone": "", "email": "", "joinedOn": "2026-04-01", "leftOn": ""}, &hired)
	english := one[string](t, `select id::text from subjects where school_id = $1 and name = 'English'`, mary)
	admin.want(204, "PUT", "/sections/"+b+"/teachers", obj{"subjectId": english, "employeeId": anil}, nil)
	assignment := func(section string) string {
		return one[string](t, `select id::text from teaching_assignments where section_id = $1`, section)
	}
	lesson := func(status int, section, period, assignment string) {
		t.Helper()
		admin.want(status, "PUT", "/sections/"+section+"/timetable", obj{"day": 1, "periodId": period, "assignmentId": assignment}, nil)
	}
	lesson(204, a, first, assignment(a))
	lesson(204, a, first, assignment(a)) // saving again is harmless
	lesson(409, b, first, assignment(b)) // Anil can't be in two rooms
	lesson(404, a, second, assignment(b))
	lesson(204, b, second, assignment(b))
	admin.want(409, "DELETE", "/periods/"+first, nil, nil)
	signIn(t, "admin").want(404, "GET", "/sections/"+a+"/timetable", nil, nil)
	signIn(t, "teacher").want(403, "PUT", "/sections/"+a+"/timetable", obj{"day": 1, "periodId": first}, nil)

	// The lesson follows the subject to its new teacher.
	admin.want(204, "PUT", "/sections/"+b+"/teachers", obj{"subjectId": english, "employeeId": hired.ID}, nil)
	var week struct{ Lessons []struct{ Teacher string } }
	parentOf(t, mary).want(200, "GET", "/sections/"+a+"/timetable", nil, &week)
	parentOf(t, mary).want(404, "GET", "/sections/"+b+"/timetable", nil, nil) // not their child's section
	admin.want(200, "GET", "/sections/"+b+"/timetable", nil, &week)
	if len(week.Lessons) != 1 || week.Lessons[0].Teacher != "Rosa Pinto" {
		t.Fatalf("lessons: %+v", week.Lessons)
	}

	// Anil is away on Monday, so his lesson needs cover.
	var asked struct{ ID string }
	admin.want(201, "POST", "/leave", obj{"employeeId": anil, "kind": "sick", "fromDate": monday, "toDate": monday, "reason": "Fever"}, &asked)
	admin.want(204, "PUT", "/leave/"+asked.ID+"/decision", obj{"status": "approved"}, nil)
	var day struct {
		Lessons []struct{ SlotID, Teacher, Reason, Cover string }
		Free    []struct{ PeriodID, ID, Name string }
	}
	admin.want(200, "GET", "/cover?date="+monday, nil, &day)
	if len(day.Lessons) != 1 || day.Lessons[0].Teacher != "Anil Varghese" || day.Lessons[0].Reason != "On leave" {
		t.Fatalf("cover: %+v", day.Lessons)
	}
	for _, f := range day.Free {
		if f.Name == "Anil Varghese" || f.Name == "Rosa Pinto" && f.PeriodID == second {
			t.Errorf("%s is not free in %s", f.Name, f.PeriodID)
		}
	}
	slot := day.Lessons[0].SlotID
	admin.want(409, "PUT", "/cover/"+slot+"?date="+monday, obj{"employeeId": anil}, nil)
	admin.want(404, "PUT", "/cover/"+slot+"?date=2026-06-16", obj{"employeeId": hired.ID}, nil) // the lesson is on Mondays
	admin.want(204, "PUT", "/cover/"+slot+"?date="+monday, obj{"employeeId": hired.ID}, nil)
	admin.want(200, "GET", "/cover?date="+monday, nil, &day)
	if day.Lessons[0].Cover != "Rosa Pinto" {
		t.Errorf("cover: %+v", day.Lessons)
	}
}

func TestAttendance(t *testing.T) {
	teacher, today := signIn(t, "teacher"), people.Today()
	five := section(t, green, "5", "A")
	path := "/sections/" + five + "/register?date=" + today
	list := register(teacher, path).Students
	if len(list) != 9 || list[0].Status != "" {
		t.Fatalf("roster: %+v", list)
	}
	child := one[string](t, `select id::text from students where name = 'Aarav Nair'`)
	parent := parentOf(t, green)
	parent.want(204, "POST", "/notifications/read", nil, nil)

	teacher.want(204, "PUT", path, marks(list, map[string]string{"Aarav Nair": "absent", "Sana Bose": "late"}), nil)
	teacher.want(204, "PUT", path, marks(list, map[string]string{"Aarav Nair": "absent", "Sana Bose": "late"}), nil)
	if got := unread(parent); strings.Count(got, "Aarav Nair was marked absent") != 1 {
		t.Errorf("parent was told %q", got)
	}
	teacher.want(204, "PUT", path, marks(list, nil), nil) // it was a mistake
	if got := unread(parent); strings.Contains(got, "absent") {
		t.Errorf("a corrected mark still says %q", got)
	}

	// Who may not.
	teacher.want(409, "PUT", path, marks(list[1:], nil), nil)
	teacher.want(409, "PUT", path, marks(append(list, list[0]), nil), nil)
	teacher.want(422, "PUT", "/sections/"+five+"/register?date="+tomorrow(), marks(list, nil), nil)
	teacher.want(422, "PUT", "/sections/"+five+"/register?date=2026-02-31", marks(list, nil), nil)
	teacher.want(422, "PUT", "/sections/"+five+"/register?date=2026-02-16", marks(list, nil), nil) // before the year began
	teacher.want(404, "GET", "/sections/"+section(t, green, "4", "A")+"/register?date="+today, nil, nil)
	signIn(t, "admin2").want(404, "GET", path, nil, nil)
	for _, who := range []string{"student", "accounts", "staff"} {
		signIn(t, who).want(403, "GET", path, nil, nil)
	}
	parent.want(403, "PUT", path, marks(list, nil), nil)

	// An absence is excused by approved leave, whichever came first.
	past := "/sections/" + five + "/register?date=" + monday
	old := register(teacher, past).Students
	teacher.want(204, "PUT", past, marks(old, map[string]string{"Aarav Nair": "absent"}), nil)
	type summary struct {
		Days     int
		Attended float64
		Marks    []struct {
			Date    string
			Missed  int
			Excused bool
		}
	}
	// The seed adds the weeks before today, so look at the one day this test marks.
	mine := func() (s summary, missed int, excused bool) {
		t.Helper()
		parent.want(200, "GET", "/students/"+child+"/attendance", nil, &s)
		for _, m := range s.Marks {
			if m.Date == monday {
				return s, m.Missed, m.Excused
			}
		}
		return s, 0, false
	}
	days := one[int](t, `select count(distinct date) from student_attendance where student_id = $1`, child)
	absent := one[int](t, `select count(*) from student_attendance where student_id = $1 and status = 'absent'`, child)
	if s, missed, excused := mine(); s.Days != days || days < 2 || s.Attended != float64(days-absent) || missed != 1 || excused {
		t.Errorf("summary: %+v", s)
	}
	var asked struct{ ID string }
	parent.want(201, "POST", "/leave", obj{"studentId": child, "kind": "sick", "fromDate": monday, "toDate": monday, "reason": "Fever"}, &asked)
	teacher.want(204, "PUT", "/leave/"+asked.ID+"/decision", obj{"status": "approved"}, nil)
	if s, _, excused := mine(); !excused {
		t.Errorf("approved leave didn't excuse the absence: %+v", s)
	}
	parent.want(404, "GET", "/students/"+list[1].ID+"/attendance", nil, nil)
	var month []struct {
		Name string
		Days int
	}
	teacher.want(200, "GET", "/sections/"+five+"/attendance?month=2026-06", nil, &month)
	if len(month) != 9 || month[0].Days != 1 {
		t.Errorf("month: %+v", month)
	}
	signIn(t, "principal").want(200, "GET", "/sections/"+five+"/attendance?month=2026-06", nil, &month)
}

func tomorrow() string {
	d := must(time.Parse(time.DateOnly, people.Today()))
	return d.AddDate(0, 0, 1).Format(time.DateOnly)
}

func TestAttendanceEveryPeriod(t *testing.T) {
	setMode(t, "period")
	defer setMode(t, "day")
	teacher, five := signIn(t, "teacher"), section(t, green, "5", "A")
	const date = "2026-06-22" // a Monday
	var day struct {
		Mode      string
		Registers []struct{ SectionID, PeriodID, Subject, TakenBy string }
	}
	teacher.want(200, "GET", "/registers?date="+date, nil, &day)
	if day.Mode != "period" || len(day.Registers) == 0 {
		t.Fatalf("registers: %+v", day)
	}
	for _, r := range day.Registers {
		if r.Subject != "English" { // the only subject this teacher has
			t.Errorf("asked to take %s", r.Subject)
		}
	}
	path := "/sections/" + five + "/register?date=" + date
	list := register(teacher, path+"&period="+day.Registers[0].PeriodID).Students
	teacher.want(409, "PUT", path, marks(list, nil), nil) // the school marks periods, not days
	sunday := "/sections/" + five + "/register?date=2026-06-21&period=" + day.Registers[0].PeriodID
	teacher.want(422, "PUT", sunday, marks(list, nil), nil)

	principal := signIn(t, "principal")
	principal.want(200, "GET", "/registers?date="+date, nil, &day)
	if len(day.Registers) != 8 {
		t.Fatalf("the principal sees %d registers, want 8", len(day.Registers))
	}
	for i, r := range day.Registers {
		absent := map[string]string{}
		if i < 2 {
			absent["Aarav Nair"] = "absent"
		}
		principal.want(204, "PUT", path+"&period="+r.PeriodID, marks(list, absent), nil)
	}
	var month []struct {
		Name     string
		Days     int
		Attended float64
		Marks    []struct{ Lessons, Missed int }
	}
	teacher.want(200, "GET", "/sections/"+five+"/attendance?month=2026-06", nil, &month)
	for _, s := range month {
		if last := s.Marks[len(s.Marks)-1]; s.Name == "Aarav Nair" && (last.Lessons != 8 || last.Missed != 2) {
			t.Errorf("marks: %+v", s)
		}
	}
	// The older day register can still be corrected after the switch.
	old := "/sections/" + five + "/register?date=" + people.Today()
	teacher.want(204, "PUT", old, marks(register(teacher, old).Students, nil), nil)
}

func TestStaffAttendance(t *testing.T) {
	vice, today := signIn(t, "vice"), people.Today()
	var list []student
	vice.want(200, "GET", "/staff-attendance?date="+today, nil, &list)
	vice.want(204, "PUT", "/staff-attendance?date="+today, marks(list, map[string]string{"Daniel Roy": "half_day"}), nil)
	daniel := one[string](t, `select id::text from employees where name = 'Daniel Roy'`)
	var s struct{ Attended float64 }
	signIn(t, "teacher").want(200, "GET", "/employees/"+daniel+"/attendance", nil, &s)
	if s.Attended != 0.5 {
		t.Errorf("half a day counts as %v", s.Attended)
	}
	signIn(t, "staff").want(404, "GET", "/employees/"+daniel+"/attendance", nil, nil)
	signIn(t, "teacher").want(403, "GET", "/staff-attendance?date="+today, nil, nil)
	vice.want(409, "PUT", "/staff-attendance?date="+today, marks(list[1:], nil), nil)
}

func TestLeave(t *testing.T) {
	parent, teacher, principal := parentOf(t, green), signIn(t, "teacher"), signIn(t, "principal")
	child := one[string](t, `select id::text from students where name = 'Aarav Nair'`)
	other := one[string](t, `select id::text from students where name = 'Sana Bose' and school_id = $1`, green)
	ask := func(c *client, status int, body obj) string {
		t.Helper()
		form := obj{"kind": "family", "fromDate": "2026-09-07", "toDate": "2026-09-09", "reason": "Wedding"}
		for k, v := range body {
			form[k] = v
		}
		var out struct{ ID string }
		c.want(status, "POST", "/leave", form, &out)
		return out.ID
	}
	teacher.want(204, "POST", "/notifications/read", nil, nil)
	id := ask(parent, 201, obj{"studentId": child})
	if got := unread(teacher); got != "Aarav Nair has asked for leave" {
		t.Errorf("class teacher was told %q", got)
	}
	ask(parent, 409, obj{"studentId": child, "fromDate": "2026-09-09", "toDate": "2026-09-12"})
	ask(parent, 422, obj{"studentId": child, "toDate": "2026-09-01"})
	ask(parent, 422, nil) // not an employee, so who is it for?
	ask(parent, 404, obj{"studentId": other})
	ask(teacher, 404, obj{"employeeId": one[string](t, `select id::text from employees where name = 'Joseph Paul'`)})
	signIn(t, "staff").want(404, "POST", "/leave/"+id+"/cancel", nil, nil)
	parent.want(403, "PUT", "/leave/"+id+"/decision", obj{"status": "approved"}, nil)
	signIn(t, "admin2").want(404, "PUT", "/leave/"+id+"/decision", obj{"status": "approved"}, nil)
	parent.want(204, "POST", "/notifications/read", nil, nil)
	teacher.want(204, "PUT", "/leave/"+id+"/decision", obj{"status": "rejected", "note": "Exam week"}, nil)
	teacher.want(404, "PUT", "/leave/"+id+"/decision", obj{"status": "approved"}, nil) // already decided
	if got := unread(parent); got != "Leave rejected for Aarav Nair" {
		t.Errorf("parent was told %q", got)
	}
	ask(parent, 201, obj{"studentId": child}) // rejected dates are free again

	// The class teacher is also a parent in this class: someone else must decide for their child.
	_, err := owner.Exec(t.Context(), `with g as (insert into guardians (school_id, user_id, name, phone)
		select $1, id, name, '+919845099999' from users where email = 'teacher@demo.test' returning id)
		insert into student_guardians (school_id, student_id, guardian_id, relation) select $1, $2, id, 'father' from g`, green, other)
	check(err)
	own := ask(teacher, 201, obj{"studentId": other})
	teacher.want(404, "PUT", "/leave/"+own+"/decision", obj{"status": "approved"}, nil)
	principal.want(204, "PUT", "/leave/"+own+"/decision", obj{"status": "approved"}, nil)

	// Nobody approves their own leave.
	mine := ask(teacher, 201, nil)
	teacher.want(404, "PUT", "/leave/"+mine+"/decision", obj{"status": "approved"}, nil)
	theirs := ask(principal, 201, nil)
	principal.want(404, "PUT", "/leave/"+theirs+"/decision", obj{"status": "approved"}, nil)
	principal.want(204, "PUT", "/leave/"+mine+"/decision", obj{"status": "approved"}, nil)
	signIn(t, "admin").want(204, "PUT", "/leave/"+theirs+"/decision", obj{"status": "approved"}, nil)

	var page struct{ Leave []struct{ Person string } }
	signIn(t, "accounts").want(200, "GET", "/leave", nil, &page)
	if len(page.Leave) != 0 {
		t.Errorf("the accountant sees other people's leave: %+v", page.Leave)
	}
	teacher.want(200, "GET", "/leave", nil, &page)
	for _, l := range page.Leave {
		if l.Person != "Aarav Nair" && l.Person != "Sana Bose" && l.Person != "Daniel Roy" {
			t.Errorf("the teacher sees leave for %s", l.Person)
		}
	}
	// Leave that has begun can't be taken back by the person who had it.
	teacher.want(409, "POST", "/leave/"+mine+"/cancel", nil, nil)
}

func TestAnnouncements(t *testing.T) {
	admin := signIn(t, "admin")
	post := func(status int, title, audience string, extra obj) string {
		t.Helper()
		form := obj{"title": title, "body": "Please read.", "audience": audience}
		for k, v := range extra {
			form[k] = v
		}
		var out struct{ ID string }
		admin.want(status, "POST", "/announcements", form, &out)
		return out.ID
	}
	post(201, "For staff", "staff", nil)
	post(201, "For families", "families", nil)
	post(201, "For 5 A", "section", obj{"sectionId": section(t, green, "5", "A")})
	post(201, "For 1 B", "section", obj{"sectionId": section(t, green, "1", "B")})
	post(422, "Which section?", "section", nil)
	gone := post(201, "Oops", "everyone", obj{"email": true})
	kept := post(201, "Holiday on Monday", "families", obj{"email": true})
	signIn(t, "teacher").want(403, "POST", "/announcements", obj{"title": "x", "body": "x", "audience": "everyone"}, nil)

	for who, want := range map[*client]string{
		parentOf(t, green):     "Holiday on Monday|Oops|For 5 A|For families|Annual sports day",
		signIn(t, "student"):   "Holiday on Monday|Oops|For 5 A|For families|Annual sports day",
		signIn(t, "teacher"):   "Oops|For 5 A|For staff|Staff meeting on Friday|Annual sports day",
		signIn(t, "accounts"):  "Oops|For staff|Staff meeting on Friday|Annual sports day",
		signIn(t, "principal"): "Holiday on Monday|Oops|For 1 B|For 5 A|For families|For staff|Staff meeting on Friday|Annual sports day",
		parentOf(t, mary):      "",
	} {
		var page struct{ Announcements []struct{ Title string } }
		who.want(200, "GET", "/announcements", nil, &page)
		titles := []string{}
		for _, a := range page.Announcements {
			titles = append(titles, a.Title)
		}
		if got := strings.Join(titles, "|"); got != want {
			t.Errorf("sees %q, want %q", got, want)
		}
	}
	admin.want(204, "DELETE", "/announcements/"+gone, nil, nil)
	if got := unread(signIn(t, "accounts")); strings.Contains(got, "Oops") || !strings.Contains(got, "For staff") {
		t.Errorf("notifications: %q", got)
	}

	// The real worker: one email per reader who has an address, and none for the one that was removed.
	worker := must(jobs.NewWorker(pool, cfg))
	check(worker.Start(t.Context()))
	defer worker.Stop(context.Background())
	const left = `select count(*) from river_job where kind like 'announcement%' and state <> 'completed'`
	for start := time.Now(); one[int](t, left) > 0; time.Sleep(50 * time.Millisecond) {
		if time.Since(start) > 15*time.Second {
			t.Fatalf("unfinished: %s", one[string](t, `select coalesce(string_agg(kind || ' ' || state || ' ' || coalesce(errors::text, ''), '; '), '') from river_job where kind like 'announcement%' and state <> 'completed'`))
		}
	}
	const emails = `select count(*) from river_job where kind = 'announcement_email' and args ->> 'announcement_id' = $1`
	if n := one[int](t, emails, kept); n != 2 { // the demo parent and student
		t.Errorf("%d emails for the families, want 2", n)
	}
	if n := one[int](t, emails, gone); n != 0 {
		t.Errorf("%d emails for a removed announcement", n)
	}
}

func TestStudentSignIn(t *testing.T) {
	admin := signIn(t, "admin")
	four := section(t, green, "4", "B")
	var logins []struct{ Name, SchoolCode, AdmissionNo, Password string }
	signIn(t, "teacher").want(403, "POST", "/sections/"+four+"/student-logins", nil, nil)
	signIn(t, "admin2").want(200, "POST", "/sections/"+four+"/student-logins", nil, &logins)
	if len(logins) != 0 {
		t.Fatal("made sign-ins in another school")
	}
	admin.want(200, "POST", "/sections/"+four+"/student-logins", nil, &logins)
	if len(logins) != 4 || logins[0].SchoolCode != "greenfield" || logins[0].Password == logins[1].Password {
		t.Fatalf("logins: %d", len(logins))
	}
	s := logins[0]
	enter := func(status int, code, no, password string) *client {
		t.Helper()
		c := &client{t: t}
		c.want(status, "POST", "/auth/student-login", obj{"schoolCode": code, "admissionNo": no, "password": password}, nil)
		return c
	}
	enter(401, "st-marys", s.AdmissionNo, s.Password)
	enter(401, "greenfield", logins[1].AdmissionNo, s.Password)
	c := enter(204, " Greenfield ", strings.ToLower(s.AdmissionNo), s.Password)

	// The printed password opens nothing until it is replaced.
	c.want(403, "GET", "/students", nil, nil)
	c.want(422, "PUT", "/auth/my-password", obj{"current": s.Password, "password": s.Password}, nil)
	c.want(422, "PUT", "/auth/my-password", obj{"current": "wrong", "password": "my own words 1"}, nil)
	c.want(204, "PUT", "/auth/my-password", obj{"current": s.Password, "password": "my own words 1"}, nil)
	var seen struct{ Students []struct{ ID, Name string } }
	c.want(200, "GET", "/students", nil, &seen)
	if len(seen.Students) != 1 || seen.Students[0].Name != s.Name {
		t.Fatalf("a student sees %+v", seen.Students)
	}
	c.want(403, "GET", "/audit-logs", nil, nil)
	enter(401, "greenfield", s.AdmissionNo, s.Password)

	// A new password from the school signs the old session out.
	id := seen.Students[0].ID
	var again struct{ Password string }
	admin.want(200, "POST", "/students/"+id+"/login", nil, &again)
	c.want(401, "GET", "/students", nil, nil)
	c = enter(204, "greenfield", s.AdmissionNo, again.Password)
	c.want(204, "PUT", "/auth/my-password", obj{"current": again.Password, "password": "my own words 2"}, nil)

	// Leaving ends access at once.
	form := obj{}
	admin.want(200, "GET", "/students/"+id, nil, &form)
	put := obj{"leftOn": people.Today()}
	for _, k := range []string{"admissionNo", "name", "dateOfBirth", "gender", "address", "admittedOn"} {
		put[k] = form[k]
	}
	admin.want(204, "PUT", "/students/"+id, put, nil)
	c.want(403, "GET", "/students", nil, nil)
	enter(401, "greenfield", s.AdmissionNo, "my own words 2")
	admin.want(409, "POST", "/students/"+id+"/login", nil, nil)
	put["leftOn"] = ""
	admin.want(204, "PUT", "/students/"+id, put, nil)

	// An account with its own email address may belong to other schools too, so a school can't reset it.
	aarav := one[string](t, `select id::text from students where name = 'Aarav Nair'`)
	admin.want(409, "POST", "/students/"+aarav+"/login", nil, nil)
	signIn(t, "student")
	check(db.WithTenant(t.Context(), pool, mary, db.Actor{Action: "test"}, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(t.Context(), `select set_student_password($1, 'x')`, id).Scan(&ok); err != nil || ok {
			t.Errorf("another school could reset the password: %v %v", ok, err)
		}
		return nil
	}))
}
