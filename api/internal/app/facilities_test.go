package app

import (
	"sync"
	"testing"

	"github.com/sandilya27/sms/api/internal/people"
)

// studentAt finds a student by admission number order, so tests don't share people by accident.
func studentAt(t *testing.T, where string, n int) string {
	t.Helper()
	return one[string](t, `select id::text from students where school_id = $1 and left_on is null and `+where+` order by admission_no desc offset $2 limit 1`, mary, n)
}

type loanPage struct {
	Total int
	Loans []struct{ ID, Title, Number, Borrower, DueOn, ReturnedOn string }
}

func TestLibrary(t *testing.T) {
	admin := signIn(t, "admin2")
	var made struct{ ID string }
	book := obj{"title": " The  Room on the Roof ", "author": "Ruskin Bond", "isbn": "978-0-14-333338-8", "category": "Stories", "shelf": "A1", "count": 2, "numbers": []string{}}
	signIn(t, "teacher").want(403, "POST", "/books", book, nil)
	// Someone has typed the number that would come next, so it is skipped.
	admin.want(201, "POST", "/books", with(book, obj{"title": "Typed", "count": 0, "numbers": []string{"LIB-00001", "X1", "X2"}}), &made)
	typed := made.ID
	admin.want(409, "POST", "/books", with(book, obj{"numbers": []string{"x1"}}), nil)
	admin.want(201, "POST", "/books", book, &made)
	var full struct {
		Title, ISBN string
		Copies      []struct{ ID, Number, State, Borrower string }
	}
	admin.want(200, "GET", "/books/"+made.ID, nil, &full)
	if full.Title != "The Room on the Roof" || full.ISBN != "9780143333388" || len(full.Copies) != 2 || full.Copies[0].Number != "LIB-00002" {
		t.Fatalf("%+v", full)
	}

	admin.want(204, "PUT", "/library/rules", obj{"days": 7, "max": 2}, nil)
	reader := studentAt(t, "true", 0)
	lend := func(number string) obj { return obj{"number": number, "studentId": reader} }
	// Two desks lend the same copy at once: one wins.
	var wait sync.WaitGroup
	got := make([]int, 4)
	for i := range got {
		c := signIn(t, "admin2")
		wait.Go(func() { got[i] = c.do("POST", "/loans", lend("lib-00002"), nil) })
	}
	wait.Wait()
	if n := one[int](t, `select count(*) from loans where school_id = $1`, mary); n != 1 {
		t.Fatalf("%v made %d loans", got, n)
	}
	admin.want(422, "POST", "/loans", obj{"number": "X1"}, nil) // to nobody
	admin.want(422, "POST", "/loans", lend("nothing"), nil)     // no such copy
	admin.want(201, "POST", "/loans", lend("X1"), nil)          //
	admin.want(409, "POST", "/loans", lend("X2"), nil)          // over the limit of 2
	admin.want(404, "GET", "/books/"+one[string](t, `select id::text from books where school_id = $1 limit 1`, green), nil, nil)
	admin.want(409, "DELETE", "/books/"+typed, nil, nil) // lent before
	copyID := full.Copies[0].ID
	admin.want(409, "PUT", "/book-copies/"+copyID, obj{"state": "withdrawn"}, nil)

	must(owner.Exec(t.Context(), `update loans set lent_on = lent_on - 20, due_on = due_on - 20 where school_id = $1 and copy_id = $2`, mary, copyID))
	var page loanPage
	admin.want(200, "GET", "/loans?show=overdue", nil, &page)
	if page.Total != 1 || page.Loans[0].Number != "LIB-00002" {
		t.Fatalf("%+v", page)
	}
	admin.want(204, "POST", "/loans/"+page.Loans[0].ID+"/renew", nil, nil)
	admin.want(200, "GET", "/loans?show=overdue", nil, &page)
	if page.Total != 0 {
		t.Fatal("still late after renewing")
	}
	admin.want(204, "PUT", "/book-copies/"+copyID, obj{"state": "lost"}, nil) // ends the loan
	admin.want(409, "POST", "/loans", lend("LIB-00002"), nil)
	var back struct{ Title, Borrower string }
	admin.want(200, "POST", "/loans/return", obj{"number": "x1"}, &back)
	if back.Title != "Typed" || back.Borrower == "" {
		t.Fatalf("%+v", back)
	}
	admin.want(409, "POST", "/loans/return", obj{"number": "x1"}, nil)
	admin.want(200, "GET", "/loans?show=returned", nil, &page)
	if page.Total != 2 {
		t.Fatalf("%+v", page)
	}
}

func TestWhoSeesLoans(t *testing.T) {
	var page loanPage
	student := signIn(t, "student")
	student.want(200, "GET", "/loans", nil, &page)
	if page.Total != 2 || page.Loans[0].Borrower != "Aarav Nair" {
		t.Fatalf("%+v", page)
	}
	parent := signIn(t, "parent")
	parent.want(204, "PUT", "/auth/school", obj{"schoolId": green}, nil)
	parent.want(200, "GET", "/loans", nil, &page)
	if page.Total != 2 {
		t.Fatalf("a parent sees %d loans", page.Total)
	}
	signIn(t, "teacher").want(200, "GET", "/loans", nil, &page)
	if page.Total != 1 || page.Loans[0].Borrower != "Daniel Roy" {
		t.Fatalf("%+v", page)
	}
	// Who has a copy isn't told to other readers.
	id := one[string](t, `select k.book_id::text from loans l join book_copies k on k.id = l.copy_id where l.school_id = $1 and l.returned_on is null limit 1`, green)
	var book struct{ Copies []struct{ Borrower string } }
	student.want(200, "GET", "/books/"+id, nil, &book)
	for _, c := range book.Copies {
		if c.Borrower != "" {
			t.Fatal("a student sees who has a book")
		}
	}
	student.want(403, "GET", "/library/borrowers?search=aa", nil, nil)

	check2 := func() int {
		must(owner.Exec(t.Context(), `select remind_loans($1::text::date)`, people.Today()))
		return one[int](t, `select count(*) from notifications n join users u on u.id = n.user_id where n.key like 'loan:%' and u.email in ('student@demo.test', 'parent@demo.test')`)
	}
	if a, b := check2(), check2(); a != 2 || b != 2 {
		t.Fatalf("reminders: %d, then %d", a, b)
	}
}

func TestDuties(t *testing.T) {
	// The exams test also makes this person a teacher.
	must(owner.Exec(t.Context(), `delete from memberships where school_id = $1 and role = 'teacher' and user_id = (select id from users where email = 'staff@demo.test')`, green))
	staff, admin := signIn(t, "staff"), signIn(t, "admin") // the seed makes staff the librarian
	staff.want(200, "GET", "/library/borrowers?search=aarav", nil, nil)
	staff.want(403, "GET", "/routes", nil, nil)
	staff.want(403, "GET", "/students", nil, nil) // a duty opens nothing else
	member := func(email string) string {
		return "/members/" + one[string](t, `select m.id::text from memberships m join users u on u.id = m.user_id where m.school_id = $1 and u.email = $2`, green, email) + "/duties"
	}
	path := member("staff@demo.test")
	staff.want(403, "PUT", path, obj{"duties": []string{"library", "transport"}}, nil)
	signIn(t, "principal").want(403, "PUT", path, obj{"duties": []string{"transport"}}, nil)
	signIn(t, "admin2").want(404, "PUT", path, obj{"duties": []string{"transport"}}, nil) // another school
	admin.want(422, "PUT", path, obj{"duties": []string{"payroll"}}, nil)
	admin.want(404, "PUT", member("student@demo.test"), obj{"duties": []string{"library"}}, nil)
	admin.want(204, "PUT", path, obj{"duties": []string{"transport"}}, nil)
	staff.want(200, "GET", "/routes", nil, nil)
	staff.want(403, "GET", "/library/borrowers?search=aarav", nil, nil)
	admin.want(204, "PUT", path, obj{"duties": []string{"library"}}, nil)
}

func TestTransport(t *testing.T) {
	admin := signIn(t, "admin2")
	stop := func(name string) obj { return obj{"name": name, "pickup": "07:10", "dropoff": ""} }
	route := obj{"name": "East", "vehicle": "KL 07", "seats": 2, "driver": "Biju", "driverPhone": "98450 30099", "stops": []obj{stop("Temple"), stop("Bridge")}}
	var made struct{ ID string }
	admin.want(422, "POST", "/routes", with(route, obj{"driverPhone": "123"}), nil)
	admin.want(422, "POST", "/routes", with(route, obj{"stops": []obj{}}), nil)
	admin.want(422, "POST", "/routes", with(route, obj{"stops": []obj{{"name": "x", "pickup": "25:00", "dropoff": ""}}}), nil)
	admin.want(201, "POST", "/routes", route, &made)
	path := "/routes/" + made.ID
	var full struct {
		Stops []struct {
			ID, Name string
			Riders   int
		}
	}
	admin.want(200, "GET", path, nil, &full)

	// Five students want two seats at once.
	var wait sync.WaitGroup
	got := make([]int, 5)
	for i := range got {
		c, student := signIn(t, "admin2"), studentAt(t, "true", i)
		wait.Go(func() { got[i] = c.do("POST", "/rides", obj{"studentId": student, "stopId": full.Stops[i%2].ID}, nil) })
	}
	wait.Wait()
	if n := one[int](t, `select count(*) from route_assignments where route_id = $1 and ended_on is null`, made.ID); n != 2 {
		t.Fatalf("%v put %d students on 2 seats", got, n)
	}
	admin.want(422, "PUT", path, with(route, obj{"seats": 1}), nil)
	admin.want(409, "DELETE", path, nil, nil)

	var rides []struct{ ID, StudentID, Stop string }
	admin.want(200, "GET", "/rides?routeId="+made.ID, nil, &rides)
	// Changing stop on a full route keeps the seat.
	other := full.Stops[0].ID
	if rides[0].Stop == full.Stops[0].Name {
		other = full.Stops[1].ID
	}
	admin.want(201, "POST", "/rides", obj{"studentId": rides[0].StudentID, "stopId": other}, nil)
	admin.want(200, "GET", path, nil, &full)
	keep := []obj{}
	for _, s := range full.Stops {
		if s.Riders == 0 {
			keep = append(keep, obj{"id": s.ID, "name": s.Name, "pickup": "", "dropoff": ""})
		}
	}
	admin.want(409, "PUT", path, with(route, obj{"stops": append(keep, stop("New"))}), nil) // a stop in use can't go

	// Leaving the school frees the seat.
	must(owner.Exec(t.Context(), `update students set left_on = greatest(current_date, admitted_on) where id = $1`, rides[0].StudentID))
	admin.want(200, "GET", "/rides?routeId="+made.ID, nil, &rides)
	if len(rides) != 1 {
		t.Fatalf("%d riders after one left", len(rides))
	}
	admin.want(204, "DELETE", "/rides/"+rides[0].ID, nil, nil)
	admin.want(404, "DELETE", "/rides/"+rides[0].ID, nil, nil)
	admin.want(204, "PUT", path, with(route, obj{"stops": []obj{stop("New")}}), nil) // past riders don't hold a stop
	admin.want(204, "DELETE", path, nil, nil)
	must(owner.Exec(t.Context(), `update students set left_on = null where school_id = $1`, mary))

	signIn(t, "student").want(200, "GET", "/rides", nil, &rides)
	if len(rides) != 1 {
		t.Fatalf("a student sees %d rides", len(rides))
	}
	signIn(t, "student").want(403, "GET", "/routes", nil, nil)
}

func TestHostel(t *testing.T) {
	admin := signIn(t, "admin2")
	var made struct{ ID string }
	hostel := obj{"name": "Mercy", "kind": "girls", "warden": "Sr Anna", "wardenPhone": ""}
	admin.want(201, "POST", "/hostels", hostel, &made)
	path := "/hostels/" + made.ID
	admin.want(204, "POST", path+"/rooms", obj{"names": []string{"1", "2"}, "beds": 1}, nil)
	admin.want(409, "POST", path+"/rooms", obj{"names": []string{"3", "1"}, "beds": 1}, nil)
	var full struct{ Rooms []struct{ ID, Name string } }
	admin.want(200, "GET", path, nil, &full)
	if len(full.Rooms) != 2 {
		t.Fatalf("%+v", full)
	}
	one1, two := full.Rooms[0].ID, full.Rooms[1].ID
	girl, girl2, boy := studentAt(t, "gender = 'female'", 0), studentAt(t, "gender = 'female'", 1), studentAt(t, "gender = 'male'", 0)
	in := func(student, room, day string) obj {
		return obj{"studentId": student, "roomId": room, "startedOn": day}
	}
	today := people.Today()

	admin.want(409, "POST", "/stays", in(boy, one1, today), nil)
	admin.want(422, "POST", "/stays", in(girl, one1, "2999-01-01"), nil)
	admin.want(201, "POST", "/stays", in(girl, one1, "2026-02-10"), nil)
	admin.want(409, "POST", "/stays", in(girl2, one1, today), nil)        // full
	admin.want(422, "POST", "/stays", in(girl, two, "2026-02-09"), nil)   // before she moved in
	admin.want(201, "POST", "/stays", in(girl, two, "2026-02-20"), nil)   // moves
	admin.want(201, "POST", "/stays", in(girl2, one1, "2026-02-21"), nil) // into the bed she left
	admin.want(422, "PUT", path, with(hostel, obj{"kind": "boys"}), nil)
	admin.want(409, "DELETE", "/rooms/"+two, nil, nil)
	admin.want(409, "DELETE", path, nil, nil)

	var stays []struct{ ID, StudentID, Room, EndedOn string }
	admin.want(200, "GET", "/stays?past=true&hostelId="+made.ID, nil, &stays)
	if len(stays) != 1 || stays[0].Room != "1" || stays[0].EndedOn != "2026-02-20" {
		t.Fatalf("%+v", stays)
	}
	admin.want(200, "GET", "/stays?hostelId="+made.ID, nil, &stays)
	for _, s := range stays {
		admin.want(422, "POST", "/stays/"+s.ID+"/end", obj{"endedOn": "2026-02-01"}, nil)
		admin.want(204, "POST", "/stays/"+s.ID+"/end", obj{"endedOn": today}, nil)
		admin.want(409, "POST", "/stays/"+s.ID+"/end", obj{"endedOn": today}, nil)
	}
	signIn(t, "student").want(200, "GET", "/stays", nil, &stays)
	if len(stays) != 0 {
		t.Fatal("a student sees other people's rooms")
	}
	signIn(t, "accounts").want(403, "POST", "/hostels", hostel, nil)
	admin.want(204, "DELETE", path, nil, nil)
}
