package app

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/jobs"
	"github.com/sandilya27/sms/api/internal/people"
)

func child(name, phone string) obj {
	return obj{"name": name, "dateOfBirth": "2019-05-02", "gender": "female", "address": "", "previousSchool": "", "guardian": "Rekha Pai", "relation": "mother", "phone": phone, "email": "rekha.pai@example.test"}
}

func with(o obj, more obj) obj {
	out := obj{}
	for k, v := range o {
		out[k] = v
	}
	for k, v := range more {
		out[k] = v
	}
	return out
}

func TestApplyingToASchool(t *testing.T) {
	admin, public := signIn(t, "admin2"), &client{t: t}
	year := yearOf(t, mary)
	class := one[string](t, `select id::text from classes where school_id = $1 and name = '1'`, mary)
	const form = "/schools/st-marys/admissions"
	apply := with(child("Ira Pai", "98860 11223"), obj{"classId": class, "agreed": true})

	public.want(409, "POST", form, apply, nil) // closed
	signIn(t, "accounts").want(403, "PUT", "/admissions/opening", obj{"yearId": yearOf(t, green)}, nil)
	admin.want(409, "PUT", "/admissions/opening", obj{"yearId": yearOf(t, green)}, nil) // another school's year
	admin.want(204, "PUT", "/admissions/opening", obj{"yearId": year}, nil)
	var open struct {
		Year    string
		Classes []struct{ ID, Name string }
	}
	public.want(200, "GET", form, nil, &open)
	if open.Year == "" || len(open.Classes) != 5 {
		t.Fatalf("%+v", open)
	}
	public.want(404, "GET", "/schools/nowhere/admissions", nil, nil)
	public.want(422, "POST", form, with(apply, obj{"agreed": false}), nil)
	public.want(422, "POST", form, with(apply, obj{"phone": "12345"}), nil)
	public.want(409, "POST", form, with(apply, obj{"classId": one[string](t, `select id::text from classes where school_id = $1 limit 1`, green)}), nil)

	// Pressing the button twice at once makes one application.
	var wait sync.WaitGroup
	got := make([]int, 4)
	for i := range got {
		c := &client{t: t}
		wait.Go(func() { got[i] = c.do("POST", form, apply, nil) })
	}
	wait.Wait()
	if n := one[int](t, `select count(*) from admission_applications where school_id = $1 and name = 'Ira Pai'`, mary); n != 1 {
		t.Fatalf("%v made %d applications", got, n)
	}
	id := one[string](t, `select id::text from admission_applications where school_id = $1 and name = 'Ira Pai'`, mary)
	number := one[string](t, `select number from admission_applications where id = $1`, id)
	if !strings.Contains(unread(admin), "New application: Ira Pai for Class 1") {
		t.Fatal("the school wasn't told: " + unread(admin))
	}

	path := "/admissions/" + id
	signIn(t, "admin").want(404, "GET", path, nil, nil) // another school
	signIn(t, "teacher").want(403, "GET", "/admissions?yearId="+yearOf(t, green), nil, nil)
	var section struct{ ID string }
	section.ID = one[string](t, `select x.id::text from sections x join classes c on c.id = x.class_id where c.school_id = $1 and c.name = '1' and x.name = 'A'`, mary)
	enrol := obj{"admissionNo": "M-9001", "admittedOn": people.Today(), "sectionId": section.ID}
	admin.want(409, "POST", path+"/enrol", enrol, nil) // not offered yet
	move := func(status int, body obj) { t.Helper(); admin.want(status, "POST", path+"/status", body, nil) }
	move(422, obj{"status": "interview"})
	move(204, obj{"status": "interview", "interviewAt": time.Now().Add(48 * time.Hour).Format(time.RFC3339), "message": "Bring a report card"})
	admin.want(204, "POST", path+"/notes", obj{"note": "SECRET-NOTE"}, nil)
	move(422, obj{"status": "offered", "offerUntil": "2020-01-01"})
	move(204, obj{"status": "offered", "offerUntil": tomorrow(), "message": "Welcome"})

	// The family needs both numbers, and never sees the school's notes.
	public.want(404, "POST", form+"/progress", obj{"number": number, "phone": "9886011224"}, nil)
	req := must(http.Post(srv.URL+"/api/v1"+form+"/progress", "application/json", strings.NewReader(`{"number":" `+strings.ToLower(number)+` ","phone":"9886011223"}`)))
	defer req.Body.Close()
	if seen := string(must(io.ReadAll(req.Body))); req.StatusCode != 200 || !strings.Contains(seen, "Welcome") || strings.Contains(seen, "SECRET") {
		t.Fatal(seen)
	}
	if n := one[int](t, `select count(*) from river_job where kind = 'admission_email'`); n < 2 {
		t.Fatalf("%d emails queued", n)
	}

	// Two people enrolling the child at once make one student, with a guardian and a seat.
	for i := range got {
		c := signIn(t, "admin2")
		wait.Go(func() { got[i] = c.do("POST", path+"/enrol", enrol, nil) })
	}
	wait.Wait()
	if n := one[int](t, `select count(*) from students s join enrollments e on e.student_id = s.id join student_guardians g on g.student_id = s.id
where s.school_id = $1 and s.name = 'Ira Pai' and e.section_id = $2 and s.id = (select student_id from admission_applications where id = $3)`, mary, section.ID, id); n != 1 {
		t.Fatalf("%v made %d students", got, n)
	}
	move(409, obj{"status": "rejected"})
	admin.want(204, "PUT", "/admissions/opening", obj{"yearId": nil}, nil)
	public.want(200, "GET", form, nil, &open)
	if open.Year != "" {
		t.Fatal("still open")
	}
}

func TestOnlyTheHeadOffersPlaces(t *testing.T) {
	vice := signIn(t, "vice")
	class := one[string](t, `select id::text from classes where school_id = $1 and name = '2'`, green)
	var made struct{ ID string }
	body := with(child("Kiaan Dutta", "9886055667"), obj{"yearId": yearOf(t, green), "classId": class})
	signIn(t, "accounts").want(403, "POST", "/admissions", body, nil)
	vice.want(201, "POST", "/admissions", body, &made)
	path := "/admissions/" + made.ID + "/status"
	vice.want(204, "POST", path, obj{"status": "review"}, nil)
	offer := obj{"status": "offered", "offerUntil": tomorrow()}
	vice.want(403, "POST", path, offer, nil)
	vice.want(403, "POST", path, obj{"status": "rejected"}, nil)
	signIn(t, "principal").want(204, "POST", path, offer, nil)
	vice.want(204, "POST", path, obj{"status": "withdrawn"}, nil)
	signIn(t, "principal").want(409, "POST", path, offer, nil) // closed until it is opened again
}

type slip struct {
	ID                    string
	RunID                 string
	Status                string
	UnpaidDays            float64
	Earned, Deducted, Net int64
	Lines                 []struct {
		Kind, Name string
		Amount     int64
		Extra      bool
	}
}

func TestPayroll(t *testing.T) {
	clerk, admin, principal := signIn(t, "accounts"), signIn(t, "admin"), signIn(t, "principal")
	who := func(no string) string {
		return one[string](t, `select id::text from employees where school_id = $1 and employee_no = $2`, green, no)
	}
	teacher, me := who("E004"), who("E005")
	salary := func(basic int64) obj {
		return obj{"since": "2026-01", "lines": []obj{{"kind": "earning", "name": "Basic pay", "amount": basic}, {"kind": "deduction", "name": "Provident fund", "amount": 180000}}}
	}
	for _, name := range []string{"teacher", "vice", "staff"} {
		signIn(t, name).want(403, "GET", "/salaries", nil, nil)
	}
	principal.want(403, "PUT", "/employees/"+teacher+"/salary", salary(2800000), nil)
	clerk.want(403, "PUT", "/employees/"+me+"/salary", salary(9900000), nil) // nobody sets their own
	clerk.want(422, "PUT", "/employees/"+teacher+"/salary", salary(100), nil)
	clerk.want(422, "PUT", "/employees/"+teacher+"/salary", with(salary(2800000), obj{"since": "2026-13"}), nil)
	clerk.want(204, "PUT", "/employees/"+teacher+"/salary", salary(2800000), nil)
	admin.want(204, "PUT", "/employees/"+me+"/salary", salary(2000000), nil)

	// February 2026 has 28 days: one absence without leave, a half day, and one absence on approved leave.
	must(owner.Exec(t.Context(), `insert into staff_attendance (school_id, employee_id, date, status, marked_by)
select $1, $2, x.day::date, x.status, u.id from users u, (values ('2026-02-03', 'absent'), ('2026-02-04', 'half_day'), ('2026-02-05', 'absent')) x (day, status) where u.email = 'principal@demo.test'`, green, teacher))
	must(owner.Exec(t.Context(), `insert into leave_requests (school_id, employee_id, kind, from_date, to_date, reason, status, requested_by, decided_by, decided_at)
select $1, $2, 'sick', '2026-02-05', '2026-02-05', 'Fever', 'approved', u.id, u.id, now() from users u where u.email = 'principal@demo.test'`, green, teacher))
	var run struct{ ID string }
	principal.want(403, "POST", "/payroll-runs", obj{"month": "2026-02"}, nil)
	clerk.want(422, "POST", "/payroll-runs", obj{"month": "2099-02"}, nil)
	clerk.want(201, "POST", "/payroll-runs", obj{"month": "2026-02"}, &run)
	clerk.want(409, "POST", "/payroll-runs", obj{"month": "2026-02"}, nil)
	path := "/payroll-runs/" + run.ID
	find := func(employee string) (s slip) {
		t.Helper()
		clerk.want(200, "GET", "/payslips/"+one[string](t, `select id::text from payslips where run_id = $1 and employee_id = $2`, run.ID, employee), nil, &s)
		return
	}
	// 28,000 less a day and a half of 28 is 26,500, less 1,800.
	if s := find(teacher); s.UnpaidDays != 1.5 || s.Earned != 2650000 || s.Net != 2470000 {
		t.Fatalf("%+v", s)
	}
	mine := find(teacher).ID
	bonus := []obj{{"kind": "earning", "name": "Exam duty", "amount": 50000}}
	clerk.want(204, "PUT", "/payslips/"+mine, obj{"unpaidDays": 0.5, "extras": bonus}, nil)
	clerk.want(422, "PUT", "/payslips/"+mine, obj{"unpaidDays": 0.3, "extras": bonus}, nil)
	clerk.want(422, "PUT", "/payslips/"+mine, obj{"unpaidDays": 29, "extras": bonus}, nil)
	clerk.want(403, "PUT", "/payslips/"+find(me).ID, obj{"unpaidDays": 0, "extras": bonus}, nil)
	// Working it out again, or a new salary, keeps what was typed.
	clerk.want(204, "POST", path+"/refresh", nil, nil)
	clerk.want(204, "PUT", "/employees/"+teacher+"/salary", salary(5600000), nil)
	if s := find(teacher); s.UnpaidDays != 0.5 || s.Earned != 5550000 || s.Net != 5370000 {
		t.Fatalf("%+v", s)
	}
	clerk.want(204, "PUT", "/payslips/"+mine, obj{"unpaidDays": nil, "extras": bonus}, nil)
	if s := find(teacher); s.UnpaidDays != 1.5 {
		t.Fatalf("%+v", s)
	}

	// Two people: whoever sends it can't approve it.
	teacherSees := signIn(t, "teacher")
	teacherSees.want(404, "GET", "/payslips/"+mine, nil, nil) // not approved yet
	admin.want(409, "POST", path+"/approve", nil, nil)
	admin.want(204, "POST", path+"/submit", nil, nil)
	admin.want(403, "POST", path+"/approve", nil, nil)
	clerk.want(403, "POST", path+"/return", obj{}, nil)
	admin.want(204, "POST", path+"/return", obj{"note": "Check the bonus"}, nil)
	clerk.want(204, "POST", path+"/submit", nil, nil)
	if !strings.Contains(unread(admin), "Payroll for February 2026 needs approval") {
		t.Fatal(unread(admin))
	}
	clerk.want(409, "PUT", "/payslips/"+mine, obj{"unpaidDays": 0, "extras": bonus}, nil)
	clerk.want(403, "POST", path+"/approve", nil, nil)
	clerk.want(409, "PUT", path+"/paid", obj{"paidOn": people.Today()}, nil)
	admin.want(204, "POST", path+"/approve", nil, nil)
	admin.want(409, "POST", path+"/approve", nil, nil)
	admin.want(409, "POST", path+"/return", obj{}, nil)
	admin.want(409, "DELETE", path, nil, nil)
	clerk.want(422, "PUT", path+"/paid", obj{"paidOn": "2026-01-31"}, nil)
	clerk.want(204, "PUT", path+"/paid", obj{"paidOn": people.Today()}, nil)

	// Nothing changes it now, not a raise and not a new name.
	before := find(teacher).Net
	clerk.want(204, "PUT", "/employees/"+teacher+"/salary", salary(3100000), nil)
	if s := find(teacher); s.Net != before || s.Status != "approved" {
		t.Fatalf("%+v", s)
	}
	for _, sql := range []string{`update payslips set unpaid_days = 0 where run_id = $1`, `delete from payslip_lines where payslip_id in (select id from payslips where run_id = $1)`, `delete from payroll_runs where id = $1`} {
		if _, err := owner.Exec(context.Background(), sql, run.ID); err == nil {
			t.Error("an approved month changed: " + sql)
		}
	}

	// People see their own payslip and nobody else's.
	if !strings.Contains(unread(teacherSees), "Your payslip for February 2026 is ready") {
		t.Fatal(unread(teacherSees))
	}
	teacherSees.want(200, "GET", "/payslips/"+mine, nil, nil)
	teacherSees.want(404, "GET", "/payslips/"+find(me).ID, nil, nil)
	teacherSees.want(404, "GET", "/payslips/"+find(me).ID+"/pdf", nil, nil)
	teacherSees.want(404, "GET", "/payslips?employeeId="+me, nil, nil)
	parentOf(t, green).want(403, "GET", "/payslips", nil, nil)
	signIn(t, "admin2").want(404, "GET", "/payslips/"+mine, nil, nil)
	get := func(c *client, path string) (string, string) {
		t.Helper()
		req := must(http.NewRequest("GET", srv.URL+"/api/v1"+path, nil))
		req.AddCookie(c.cookie)
		res := must(http.DefaultClient.Do(req))
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
		return res.Header.Get("Content-Type"), string(must(io.ReadAll(res.Body)))
	}
	if kind, body := get(teacherSees, "/payslips/"+mine+"/pdf"); kind != "application/pdf" || !strings.HasPrefix(body, "%PDF") {
		t.Fatal(kind)
	}
	teacherSees.want(403, "GET", path+"/file", nil, nil)
	if _, body := get(clerk, path+"/file"); !strings.Contains(body, "Exam duty") || !strings.Contains(body, "E004,Daniel Roy") {
		t.Fatal(body)
	}
}

func TestPayrollSplitsAMonth(t *testing.T) {
	// Joining on 11 January and leaving on 20 January leaves 21 of 31 days unpaid.
	ctx, id := t.Context(), uuid.New()
	must(owner.Exec(ctx, `insert into employees (id, school_id, employee_no, name, kind, job_title, phone, email, joined_on, left_on) values ($1, $2, 'E900', 'Short Stay', 'staff', '', '+919845000900', '', '2026-01-11', '2026-01-20')`, id, mary))
	must(owner.Exec(ctx, `insert into salary_structures (school_id, employee_id, starts_on) values ($1, $2, '2026-01-01')`, mary, id))
	if n := one[float64](t, `select unpaid::float8 from payroll_due('2026-01-01') where employee_id = $1`, id); n != 21 {
		t.Fatalf("%v days", n)
	}
	if n := one[int](t, `select count(*) from payroll_due('2026-02-01') where employee_id = $1`, id); n != 0 {
		t.Fatal("paid after leaving")
	}
}

func TestWorkerSendsAdmissionNews(t *testing.T) {
	ctx := t.Context()
	event := one[uuid.UUID](t, `select e.id from admission_events e join admission_applications a on a.id = e.application_id where a.school_id = $1 and a.name = 'Zoya Ansari' and e.status = 'interview'`, green)
	must(owner.Exec(ctx, `update admission_applications set email = 'nadeem@example.test' where school_id = $1 and name = 'Zoya Ansari'`, green))
	worker := must(jobs.NewWorker(pool, cfg))
	check(worker.Start(ctx))
	defer worker.Stop(context.Background())
	must(worker.Insert(ctx, jobs.AdmissionEmail{SchoolID: green, EventID: event}, nil))
	for range 100 {
		if one[bool](t, `select exists (select from river_job where state = 'completed' and kind = 'admission_email' and args ->> 'event_id' = $1)`, event.String()) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("the email was not sent within 10 seconds")
}
