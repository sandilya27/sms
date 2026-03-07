package app

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type sheetRow struct {
	Section, SectionID, PaperID, Subject string
	Students, Done                       int
	Yours                                bool
}
type examPage struct {
	PublishedAt *string
	Papers      []struct{ ID, Subject, ClassID, SubjectID, Date string }
	Sheets      []sheetRow
}
type markSheet struct {
	Published bool
	Students  []struct {
		ID, Name        string
		Score, Internal *float64
	}
}

func getExam(c *client, id string) (e examPage) {
	c.t.Helper()
	c.want(200, "GET", "/exams/"+id, nil, &e)
	return
}

func yearOf(t *testing.T, school uuid.UUID) string {
	return one[string](t, `select id::text from academic_years where school_id = $1 and name = '2026–27'`, school)
}

// A whole term at Greenfield: set up, mark, publish, correct, publish again.
func TestTermIsClosed(t *testing.T) {
	admin, teacher, parent := signIn(t, "admin"), signIn(t, "teacher"), parentOf(t, green)
	year := yearOf(t, green)
	class := one[string](t, `select id::text from classes where school_id = $1 and name = '5'`, green)
	subject := func(name string) string {
		return one[string](t, `select id::text from subjects where school_id = $1 and name = $2`, green, name)
	}
	var exam struct{ ID string }
	admin.want(201, "POST", "/exams", obj{"yearId": year, "name": "Unit test"}, &exam)
	admin.want(409, "POST", "/exams", obj{"yearId": year, "name": "unit TEST"}, nil)
	admin.want(409, "POST", "/exams/"+exam.ID+"/publish", nil, nil) // no papers
	teacher.want(403, "POST", "/exams", obj{"yearId": year, "name": "Mine"}, nil)
	parent.want(403, "GET", "/exams/"+exam.ID, nil, nil)

	paper := func(name, date string, max int) obj {
		p := obj{"subjectId": subject(name), "maxMarks": max, "internalMax": 0, "date": date, "startsAt": "", "endsAt": ""}
		if date != "" {
			p["startsAt"], p["endsAt"] = "09:00", "10:00"
		}
		return p
	}
	papers := "/exams/" + exam.ID + "/papers"
	set := func(status int, list ...obj) {
		t.Helper()
		admin.want(status, "PUT", papers, obj{"classIds": []string{class}, "papers": list}, nil)
	}
	set(422, paper("English", "2026-07-06", 40), paper("Hindi", "2026-07-06", 40)) // at the same time
	set(422, paper("English", "2025-07-06", 40))                                   // last year
	set(204, paper("English", "2026-07-06", 40), paper("Mathematics", "2026-07-07", 40), paper("Hindi", "", 40))
	set(204, paper("English", "2026-07-06", 40), paper("Mathematics", "2026-07-07", 40)) // Hindi removed

	// Daniel is class teacher of 5 A, so he sees that section only and may mark all of it.
	sheets := map[string]sheetRow{}
	for _, s := range getExam(teacher, exam.ID).Sheets {
		if s.Section != "5 A" || !s.Yours {
			t.Errorf("teacher sees %+v", s)
		}
		sheets[s.Subject] = s
	}
	if len(sheets) != 2 {
		t.Fatalf("sheets: %+v", sheets)
	}
	b := section(t, green, "5", "B")
	english := "/papers/" + sheets["English"].PaperID + "/sections/"
	mine := english + sheets["English"].SectionID + "/marks"
	teacher.want(404, "GET", english+b+"/marks", nil, nil)
	parent.want(403, "GET", mine, nil, nil)
	signIn(t, "accounts").want(403, "GET", mine, nil, nil)
	signIn(t, "admin2").want(404, "GET", mine, nil, nil) // another school

	fill := func(c *client, path string, score float64) {
		t.Helper()
		var s markSheet
		c.want(200, "GET", path, nil, &s)
		list := []obj{}
		for _, m := range s.Students {
			list = append(list, obj{"id": m.ID, "absent": false, "score": score, "internal": nil})
		}
		c.want(204, "PUT", path, obj{"marks": list}, nil)
	}
	aarav := one[string](t, `select id::text from students where admission_no = 'G-1001'`)
	mark := func(status int, m obj) {
		t.Helper()
		m["id"] = aarav
		teacher.want(status, "PUT", mine, obj{"marks": []obj{m}}, nil)
	}
	mark(422, obj{"absent": false, "score": 40.5, "internal": nil}) // above the maximum
	mark(422, obj{"absent": false, "score": -1, "internal": nil})
	mark(422, obj{"absent": false, "score": 10.25, "internal": nil})
	mark(422, obj{"absent": true, "score": 10, "internal": nil})
	mark(422, obj{"absent": false, "score": 10, "internal": 1}) // the paper has no internal part
	stranger := one[string](t, `select e.student_id::text from enrollments e where e.section_id = $1 limit 1`, b)
	teacher.want(409, "PUT", mine, obj{"marks": []obj{{"id": stranger, "absent": false, "score": 1, "internal": nil}}}, nil)

	fill(teacher, mine, 30)
	mark(204, obj{"absent": true, "score": nil, "internal": nil})
	mark(204, obj{"absent": false, "score": nil, "internal": nil}) // clears it
	if n := one[int](t, `select count(*)::int from marks where student_id = $1 and paper_id = $2`, aarav, sheets["English"].PaperID); n != 0 {
		t.Error("the mark was not cleared")
	}
	mark(204, obj{"absent": false, "score": 37.5, "internal": nil})
	set(409, paper("English", "2026-07-06", 37), paper("Mathematics", "2026-07-07", 40)) // marks are higher
	set(409, paper("Mathematics", "2026-07-07", 40))                                     // marks exist
	admin.want(409, "DELETE", "/exams/"+exam.ID, nil, nil)

	remarks := "/exams/" + exam.ID + "/sections/" + sheets["English"].SectionID + "/remarks"
	teacher.want(204, "PUT", remarks, obj{"remarks": []obj{{"id": aarav, "text": " Doing  well. "}}}, nil)
	teacher.want(404, "PUT", "/exams/"+exam.ID+"/sections/"+b+"/remarks", obj{"remarks": []obj{}}, nil)

	publish := "/exams/" + exam.ID + "/publish"
	admin.want(409, "POST", publish, nil, nil) // three sheets are empty
	for _, s := range getExam(admin, exam.ID).Sheets {
		if s.Done < s.Students {
			fill(admin, "/papers/"+s.PaperID+"/sections/"+s.SectionID+"/marks", 12)
		}
	}
	teacher.want(403, "POST", publish, nil, nil)
	results := func() (r struct {
		Cards []struct {
			ID, Exam, Grade string
			Percent         float64
			Passed          bool
		}
	}) {
		t.Helper()
		parent.want(200, "GET", "/students/"+aarav+"/results", nil, &r)
		return
	}
	before := len(results().Cards)
	admin.want(204, "POST", publish, nil, nil)
	admin.want(409, "POST", publish, nil, nil)
	if !strings.Contains(unread(parent), "Aarav Nair's report card for Unit test is ready") {
		t.Errorf("parent was not told: %s", unread(parent))
	}
	cards := results().Cards
	if len(cards) != before+1 || cards[0].Exam != "Unit test" || cards[0].Percent != 61.9 || cards[0].Grade != "B2" || cards[0].Passed {
		t.Fatalf("results: %+v", cards)
	}
	mark(409, obj{"absent": false, "score": 40, "internal": nil})
	teacher.want(409, "PUT", remarks, obj{"remarks": []obj{}}, nil)
	set(409, paper("English", "", 40))

	// The card is a copy, so a new name or grade scale does not reach it.
	var card struct{ Student, Remark, Section, Grade string }
	check(func() error {
		_, err := owner.Exec(t.Context(), `update students set name = 'Aarav K Nair' where id = $1`, aarav)
		return err
	}())
	defer func() { _, _ = owner.Exec(t.Context(), `update students set name = 'Aarav Nair' where id = $1`, aarav) }()
	admin.want(422, "PUT", "/grade-scale", obj{"passPercent": 40, "bands": []obj{{"name": "A", "from": 50}, {"name": "B", "from": 60}}}, nil)
	admin.want(204, "PUT", "/grade-scale", obj{"passPercent": 20, "bands": []obj{{"name": "Good", "from": 50}, {"name": "Fair", "from": 0}}}, nil)
	parent.want(200, "GET", "/report-cards/"+cards[0].ID, nil, &card)
	if card.Student != "Aarav Nair" || card.Remark != "Doing well." || card.Section != "5 A" || card.Grade != "B2" {
		t.Errorf("card: %+v", card)
	}

	pdf := func(c *client, path string) (int, []byte) {
		req := must(http.NewRequestWithContext(t.Context(), "GET", srv.URL+"/api/v1"+path, nil))
		req.AddCookie(c.cookie)
		res := must(http.DefaultClient.Do(req))
		defer res.Body.Close()
		return res.StatusCode, must(io.ReadAll(res.Body))
	}
	if code, body := pdf(parent, "/report-cards/"+cards[0].ID+"/pdf"); code != 200 || !bytes.HasPrefix(body, []byte("%PDF-")) {
		t.Errorf("pdf: %d, %d bytes", code, len(body))
	}
	other := one[string](t, `select id::text from report_cards where exam_id = $1 and student_id = $2`, exam.ID, stranger)
	for _, path := range []string{"/report-cards/" + other, "/report-cards/" + other + "/pdf", "/students/" + stranger + "/results"} {
		parent.want(404, "GET", path, nil, nil) // someone else's child
		teacher.want(404, "GET", path, nil, nil)
	}
	if code, _ := pdf(teacher, "/exams/"+exam.ID+"/sections/"+b+"/report-cards"); code != 404 {
		t.Errorf("teacher printed another section: %d", code)
	}
	if code, body := pdf(teacher, "/exams/"+exam.ID+"/sections/"+sheets["English"].SectionID+"/report-cards"); code != 200 || !bytes.HasPrefix(body, []byte("%PDF-")) {
		t.Errorf("section pdf: %d", code)
	}

	// Reopening takes the cards back until they are published again.
	admin.want(204, "DELETE", publish, nil, nil)
	if n := len(results().Cards); n != before || strings.Contains(unread(parent), "Unit test") {
		t.Errorf("%d cards after reopening, unread: %s", n, unread(parent))
	}
	mark(204, obj{"absent": false, "score": 40, "internal": nil})
	admin.want(204, "POST", publish, nil, nil)
	if c := results().Cards[0]; c.Percent != 65 || c.Grade != "Good" || !c.Passed {
		t.Errorf("after correcting: %+v", c)
	}

	// Next term's exam starts from this one's papers, without its dates.
	var next struct{ ID string }
	admin.want(201, "POST", "/exams", obj{"yearId": year, "name": "Unit test 2", "copyFrom": exam.ID}, &next)
	if p := getExam(admin, next.ID).Papers; len(p) != 2 || p[0].Date != "" {
		t.Errorf("copied papers: %+v", p)
	}
	admin.want(204, "DELETE", "/exams/"+next.ID, nil, nil)
}

func TestSubjectTeacherMarksOneSubject(t *testing.T) {
	admin := signIn(t, "admin")
	// Joseph teaches Science in 5 B and nothing else.
	joseph := one[string](t, `select id::text from employees where school_id = $1 and employee_no = 'E006'`, green)
	science := one[string](t, `select id::text from subjects where school_id = $1 and name = 'Science'`, green)
	b := section(t, green, "5", "B")
	admin.want(204, "PUT", "/sections/"+b+"/teachers", obj{"subjectId": science, "employeeId": joseph}, nil)
	check(func() error {
		_, err := owner.Exec(t.Context(), `insert into memberships (school_id, user_id, role) select $1, user_id, 'teacher' from employees where id = $2 on conflict do nothing`, green, joseph)
		return err
	}())
	c := signIn(t, "staff")
	final := one[string](t, `select id::text from exams where school_id = $1 and name = 'Final'`, green)
	n := 0
	for _, s := range getExam(c, final).Sheets {
		path := "/papers/" + s.PaperID + "/sections/" + s.SectionID + "/marks"
		if s.Yours != (s.Subject == "Science") {
			t.Errorf("sheet: %+v", s)
		}
		if s.Yours {
			n++
			c.want(200, "GET", path, nil, nil)
		} else {
			c.want(404, "GET", path, nil, nil)
			c.want(404, "PUT", path, obj{"marks": []obj{}}, nil)
		}
	}
	if n != 1 {
		t.Errorf("%d sheets are theirs", n)
	}
	c.want(403, "PUT", "/exams/"+final+"/sections/"+b+"/remarks", obj{"remarks": []obj{}}, nil) // not the class teacher
}

func TestPromotion(t *testing.T) {
	admin := signIn(t, "admin2") // St. Mary's, so other tests' classes stay as they are
	from := section(t, mary, "4", "A")
	type promotion struct {
		NextYearID          *string
		NextYear, NextClass string
		Sections            []struct {
			ID, Section        string
			Repeats            bool
			Capacity, Students int
		}
		Students []struct {
			ID            string
			NextSectionID *string
		}
	}
	load := func(section string) (p promotion) {
		t.Helper()
		admin.want(200, "GET", "/sections/"+section+"/promotion", nil, &p)
		return
	}
	path := "/sections/" + from + "/promotion"
	p := load(from)
	if p.NextYearID != nil || p.NextClass != "5" || len(p.Students) < 4 {
		t.Fatalf("before next year exists: %+v", p)
	}
	place := func(status int, list ...obj) {
		t.Helper()
		admin.want(status, "PUT", path, obj{"students": list}, nil)
	}
	place(409, obj{"id": p.Students[0].ID, "sectionId": from, "leaving": false}) // no next year yet

	var year struct{ ID string }
	admin.want(201, "POST", "/academic-years", obj{"name": "2027–28", "startsOn": "2027-04-01", "endsOn": "2028-03-31"}, &year)
	admin.want(204, "POST", "/academic-years/"+year.ID+"/copy-sections", nil, nil)
	admin.want(409, "POST", "/academic-years/"+year.ID+"/copy-sections", nil, nil)
	p = load(from)
	if p.NextYear != "2027–28" || len(p.Sections) != 4 || !p.Sections[0].Repeats || p.Sections[2].Section != "5 A" || p.Sections[2].Repeats {
		t.Fatalf("next year: %+v", p)
	}
	again, up := p.Sections[0].ID, p.Sections[2].ID
	one1, two, three, four := p.Students[0].ID, p.Students[1].ID, p.Students[2].ID, p.Students[3].ID
	third := one[string](t, `select x.id::text from sections x join classes c on c.id = x.class_id where x.year_id = $1 and c.name = '3' and x.name = 'A'`, year.ID)
	place(409, obj{"id": one1, "sectionId": third, "leaving": false}) // down a class
	place(422, obj{"id": one1, "sectionId": up, "leaving": true})
	place(422, obj{"id": one1, "leaving": false})
	stranger := one[string](t, `select id::text from students where admission_no = 'G-1001'`)
	place(409, obj{"id": stranger, "sectionId": up, "leaving": false})
	signIn(t, "admin").want(404, "GET", path, nil, nil)

	// Two seats for three students: nobody moves.
	admin.want(204, "PUT", "/sections/"+up, obj{"name": "A", "capacity": 2}, nil)
	seat := func(id string) obj { return obj{"id": id, "sectionId": up, "leaving": false} }
	place(409, seat(one1), seat(two), seat(three))
	if n := one[int](t, `select count(*)::int from enrollments where year_id = $1`, year.ID); n != 0 {
		t.Fatalf("%d students moved", n)
	}
	list := []obj{seat(one1), seat(two), {"id": three, "sectionId": again, "leaving": false}, {"id": four, "leaving": true}}
	place(204, list...)
	p = load(from)
	for _, s := range p.Students {
		if s.ID == four {
			t.Error("the leaver is still listed")
		}
	}
	if *p.Students[0].NextSectionID != up || *p.Students[2].NextSectionID != again || p.Sections[2].Students != 2 {
		t.Errorf("after: %+v", p)
	}
	place(409, list...)                                               // the leaver has gone
	place(204, list[:3]...)                                           // saving the rest again is harmless
	place(204, obj{"id": one1, "sectionId": again, "leaving": false}) // a change of mind
	if last := load(section(t, mary, "5", "A")); last.NextClass != "" || len(last.Sections) != 2 {
		t.Errorf("top class: %+v", last)
	}
}
