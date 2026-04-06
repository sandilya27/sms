package app

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/people"
)

type invoice struct {
	ID, Number, Title                       string
	VoidedAt                                *string
	Online                                  bool
	Billed, Waived, Paid, Refunded, Balance int64
	Payments                                []struct{ ID, Number, Method, RecordedBy string }
	Waivers                                 []struct{ ID, Status string }
}

func getInvoice(c *client, id string) (i invoice) {
	c.t.Helper()
	c.want(200, "GET", "/invoices/"+id, nil, &i)
	return
}

func pay(amount int64, method, reference string) obj {
	return obj{"requestId": uuid.NewString(), "amount": amount, "method": method, "reference": reference, "receivedOn": people.Today()}
}

// charge bills one student and returns the invoice.
func charge(t *testing.T, student string, amount int64) string {
	t.Helper()
	var made struct{ ID string }
	signIn(t, "accounts").want(201, "POST", "/students/"+student+"/invoices", obj{"title": "Lost book", "dueOn": "2027-01-10", "lines": []obj{{"name": "Book", "amount": amount}}}, &made)
	return made.ID
}

func aarav(t *testing.T, school uuid.UUID) string {
	return one[string](t, `select s.id::text from students s join student_guardians l on l.student_id = s.id join guardians g on g.id = l.guardian_id join users u on u.id = g.user_id
where s.school_id = $1 and u.email = 'parent@demo.test' order by s.admission_no limit 1`, school)
}

func TestFeeIsBilledOnce(t *testing.T) {
	clerk, principal, parent := signIn(t, "accounts"), signIn(t, "principal"), parentOf(t, green)
	year := yearOf(t, green)
	class := func(name string) string {
		return one[string](t, `select id::text from classes where school_id = $1 and name = $2`, green, name)
	}
	var fee struct{ ID string }
	body := obj{"yearId": year, "name": "Annual day", "dueOn": "2027-02-10"}
	principal.want(403, "POST", "/fees", body, nil)
	parent.want(403, "GET", "/academic-years/"+year+"/fees", nil, nil)
	for _, who := range []string{"teacher", "vice", "staff"} {
		signIn(t, who).want(403, "GET", "/invoices", nil, nil)
	}
	clerk.want(422, "POST", "/fees", obj{"yearId": year, "name": "Annual day", "dueOn": "2027-02-31"}, nil)
	clerk.want(201, "POST", "/fees", body, &fee)
	clerk.want(409, "POST", "/fees", body, nil)
	path := "/fees/" + fee.ID
	clerk.want(409, "POST", path+"/issue", nil, nil) // no amounts yet
	amounts := func(status int, class string, amount any) {
		t.Helper()
		clerk.want(status, "PUT", path+"/amounts", obj{"classIds": []string{class}, "lines": []obj{{"name": "Costume", "amount": amount}, {"name": "Food", "amount": 5000}}}, nil)
	}
	amounts(422, class("5"), -5)
	amounts(422, class("5"), 10.5)
	amounts(204, class("5"), 40000)
	amounts(204, class("5"), 45000) // replaces
	amounts(409, one[string](t, `select id::text from classes where school_id = $1 limit 1`, mary), 45000)

	// Two people pressing the button together make one set of invoices.
	var wait sync.WaitGroup
	got := make([]int, 4)
	for i := range got {
		c := signIn(t, "accounts")
		wait.Go(func() { got[i] = c.do("POST", path+"/issue", nil, nil) })
	}
	wait.Wait()
	made := 0
	for _, status := range got {
		if status == 204 {
			made++
		}
	}
	if n := one[int](t, `select count(*) from invoices where structure_id = $1`, fee.ID); made != 1 || n != 13 {
		t.Fatalf("%v made %d invoices", got, n)
	}
	if n := one[int](t, `select count(*) - count(distinct number) from invoices where school_id = $1`, green); n != 0 {
		t.Fatalf("%d repeated invoice numbers", n)
	}
	if n := one[int](t, `select count(*) from invoice_balances b join invoices i on i.id = b.id where i.structure_id = $1 and b.balance = 50000`, fee.ID); n != 13 {
		t.Fatalf("%d right balances", n)
	}
	if !strings.Contains(unread(parent), "Annual day for Aarav Nair, due 10 Feb") {
		t.Fatal("the family wasn't told: " + unread(parent))
	}
	amounts(409, class("5"), 1) // closed
	clerk.want(204, "PUT", path, obj{"name": "Annual day", "dueOn": "2027-02-20"}, nil)

	var page struct {
		Total    int
		Invoices []invoice
	}
	clerk.want(200, "GET", "/invoices?feeId="+fee.ID+"&state=unpaid&search=aarav", nil, &page)
	if page.Total != 1 {
		t.Fatalf("found %d", page.Total)
	}
	mine := page.Invoices[0].ID

	// A voided invoice stays gone. A withdrawn fee can be corrected and sent again.
	clerk.want(204, "POST", "/invoices/"+mine+"/void", obj{"reason": "Not taking part"}, nil)
	clerk.want(409, "POST", path+"/issue", nil, nil)
	clerk.want(409, "POST", "/invoices/"+mine+"/payments", pay(100, "cash", ""), nil)
	clerk.want(204, "POST", path+"/withdraw", obj{"reason": "Wrong amount"}, nil)
	if strings.Contains(unread(parent), "Annual day") {
		t.Error("the notice about a withdrawn invoice is still there")
	}
	amounts(204, class("5"), 30000)
	clerk.want(204, "POST", path+"/issue", nil, nil)
	clerk.want(200, "GET", "/invoices?feeId="+fee.ID+"&state=unpaid&search=aarav", nil, &page)
	clerk.want(201, "POST", "/invoices/"+page.Invoices[0].ID+"/payments", pay(35000, "cash", ""), nil)
	clerk.want(409, "POST", path+"/withdraw", obj{"reason": "Too late"}, nil)
	clerk.want(409, "DELETE", path, nil, nil)
}

func TestPaymentsAddUp(t *testing.T) {
	clerk := signIn(t, "accounts")
	id := charge(t, aarav(t, green), 100000)
	path := "/invoices/" + id
	for _, who := range []string{"principal", "teacher", "student"} {
		signIn(t, who).want(403, "POST", path+"/payments", pay(100, "cash", ""), nil)
	}
	clerk.want(422, "POST", path+"/payments", pay(100001, "cash", ""), nil)
	clerk.want(422, "POST", path+"/payments", pay(0, "cash", ""), nil)
	clerk.want(422, "POST", path+"/payments", pay(100, "cheque", " "), nil) // no reference
	clerk.want(422, "POST", path+"/payments", pay(100, "online", "x"), nil) // only the gateway may
	late := pay(100, "cash", "")
	late["receivedOn"] = "2999-01-01"
	clerk.want(422, "POST", path+"/payments", late, nil)

	// The same form sent four times at once is one payment, and other payments can't overfill the invoice.
	same := pay(60000, "upi", "612345678901")
	var wait sync.WaitGroup
	got := make([]int, 8)
	for i := range got {
		c, body := signIn(t, "accounts"), same
		if i >= 4 {
			body = pay(30000, "cash", "")
		}
		wait.Go(func() { got[i] = c.do("POST", path+"/payments", body, nil) })
	}
	wait.Wait()
	i := getInvoice(clerk, id)
	if i.Balance < 0 || i.Paid != 60000 && i.Paid != 90000 || one[int](t, `select count(*) from payments where request_id = $1`, same["requestId"]) > 1 {
		t.Fatalf("%v left %+v", got, i)
	}
	if i.Balance > 0 {
		clerk.want(201, "POST", path+"/payments", pay(i.Balance, "cash", ""), nil)
	}
	clerk.want(409, "POST", path+"/payments", pay(1, "cash", ""), nil)
	i = getInvoice(clerk, id)
	if i.Balance != 0 || i.Paid != 100000 {
		t.Fatalf("%+v", i)
	}

	// A refund can't be more than its payment, even in two halves at once.
	first := one[string](t, `select id::text from payments where invoice_id = $1 order by number limit 1`, id)
	worth := one[int64](t, `select amount from payments where id = $1`, first)
	back := func(amount int64) obj {
		return obj{"requestId": uuid.NewString(), "amount": amount, "method": "cheque", "refundedOn": people.Today(), "reason": "Cheque returned"}
	}
	clerk.want(422, "POST", "/payments/"+first+"/refunds", back(worth+1), nil)
	early := back(1)
	early["refundedOn"] = "2026-01-01"
	clerk.want(422, "POST", "/payments/"+first+"/refunds", early, nil)
	clerk.want(409, "POST", path+"/void", obj{"reason": "Mistake"}, nil) // money still held
	for n := range got[:3] {
		c, body := signIn(t, "accounts"), back(worth*2/3)
		wait.Go(func() { got[n] = c.do("POST", "/payments/"+first+"/refunds", body, nil) })
	}
	wait.Wait()
	if i = getInvoice(clerk, id); i.Refunded != worth*2/3 || i.Balance != worth*2/3 {
		t.Fatalf("%v %+v", got[:3], i)
	}

	// Nothing about money can be changed or removed, even by the app itself.
	for _, sql := range []string{`update payments set amount = 1`, `delete from payments`, `update invoice_lines set amount = 1`, `delete from invoices`, `delete from refunds`, `update waivers set amount = 1`, `delete from payment_events`} {
		tx := must(pool.Begin(t.Context()))
		must(tx.Exec(t.Context(), `set local role app_school`))
		if _, err := tx.Exec(t.Context(), sql); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("%s: %v", sql, err)
		}
		check(tx.Rollback(t.Context()))
	}
	if n := one[int](t, `select count(*) - count(distinct number) from payments where school_id = $1`, green); n != 0 {
		t.Errorf("%d repeated receipt numbers", n)
	}
}

func TestConcessionNeedsSomeoneElse(t *testing.T) {
	clerk, admin := signIn(t, "accounts"), signIn(t, "admin")
	id := charge(t, aarav(t, green), 100000)
	ask := func(c *client, amount int64) string {
		t.Helper()
		var w struct{ ID string }
		c.want(201, "POST", "/invoices/"+id+"/waivers", obj{"amount": amount, "reason": "Hardship"}, &w)
		return "/waivers/" + w.ID + "/decision"
	}
	clerk.want(422, "POST", "/invoices/"+id+"/waivers", obj{"amount": 100001, "reason": "Hardship"}, nil)
	mine, theirs := ask(admin, 1000), ask(clerk, 40000)
	if n := len(getInvoice(parentOf(t, green), id).Waivers); n != 0 {
		t.Error("the family sees a concession nobody has approved")
	}
	if i := getInvoice(clerk, id); i.Balance != 100000 {
		t.Fatalf("a request changed the balance: %+v", i)
	}
	yes := obj{"approve": true}
	admin.want(403, "POST", mine, yes, nil) // asked for it
	clerk.want(403, "POST", theirs, yes, nil)
	signIn(t, "principal").want(403, "POST", theirs, yes, nil)
	big := ask(clerk, 90000)
	admin.want(204, "POST", theirs, yes, nil)
	admin.want(409, "POST", theirs, yes, nil)
	admin.want(409, "POST", big, yes, nil) // no longer fits
	admin.want(204, "POST", big, obj{"approve": false}, nil)
	if i := getInvoice(clerk, id); i.Balance != 60000 || i.Waived != 40000 {
		t.Fatalf("%+v", i)
	}

	// Being an admin doesn't let anyone decide for their own child.
	must(owner.Exec(t.Context(), `insert into memberships (school_id, user_id, role) select $1, id, 'school_admin' from users where email = 'parent@demo.test'`, green))
	defer func() {
		must(owner.Exec(t.Context(), `delete from memberships where role = 'school_admin' and user_id = (select id from users where email = 'parent@demo.test')`))
	}()
	parentOf(t, green).want(403, "POST", mine, yes, nil)
}

func TestPayingOnline(t *testing.T) {
	parent, clerk := parentOf(t, green), signIn(t, "accounts")
	id := charge(t, aarav(t, green), 75000)
	path := "/invoices/" + id
	clerk.want(403, "POST", path+"/checkout", nil, nil)
	signIn(t, "student").want(403, "POST", path+"/checkout", nil, nil)
	other := charge(t, one[string](t, `select s.id::text from students s where s.school_id = $1 and s.id::text <> $2 and s.left_on is null limit 1`, green, aarav(t, green)), 500)
	parent.want(404, "GET", "/invoices/"+other, nil, nil)
	parent.want(404, "POST", "/invoices/"+other+"/checkout", nil, nil)

	anyone := &client{t: t}
	begin := func() string {
		t.Helper()
		var page struct{ URL string }
		parent.want(200, "POST", path+"/checkout", nil, &page)
		return must(url.Parse(page.URL)).Query().Get("token")
	}
	end := func(status int, token, outcome string) {
		t.Helper()
		anyone.want(status, "POST", "/mock-checkout", obj{"token": token, "outcome": outcome}, nil)
	}
	end(204, begin(), "cancelled")
	failed := begin()
	end(204, failed, "failed")
	if i := getInvoice(parent, id); i.Balance != 75000 || len(i.Payments) != 0 {
		t.Fatalf("a failed payment changed something: %+v", i)
	}
	end(404, "x"+failed, "paid")

	// Paid on five clicks at once: one payment, one receipt.
	token := begin()
	stale := begin() // another tab
	var wait sync.WaitGroup
	for range 5 {
		wait.Go(func() { end(204, token, "paid") })
	}
	wait.Wait()
	end(204, token, "failed") // too late to change anything
	i := getInvoice(parent, id)
	if i.Balance != 0 || len(i.Payments) != 1 || i.Payments[0].Method != "online" {
		t.Fatalf("%+v", i)
	}
	if !strings.Contains(unread(parent), i.Payments[0].Number) {
		t.Error("the family wasn't told about the receipt")
	}
	parent.want(409, "POST", path+"/checkout", nil, nil)

	// Money that arrives twice is kept, shown as overpaid and can be given back.
	end(204, stale, "paid")
	if i = getInvoice(clerk, id); i.Balance != -75000 || len(i.Payments) != 2 {
		t.Fatalf("%+v", i)
	}
	clerk.want(204, "POST", "/payments/"+i.Payments[1].ID+"/refunds", obj{"requestId": uuid.NewString(), "amount": 75000, "method": "online", "refundedOn": people.Today(), "reason": "Paid twice"}, nil)

	// A webhook without the right signature does nothing.
	forged := obj{"id": "1", "attemptId": uuid.NewString(), "amount": 1, "status": "paid"}
	anyone.want(401, "POST", "/payment-events/mock/"+green.String(), forged, nil)
	if s := anyone.do("POST", "/payment-events/mock/"+green.String(), forged, nil, "X-Mock-Signature", strings.Repeat("0", 64)); s != 401 {
		t.Errorf("a forged signature got %d", s)
	}
	anyone.want(404, "POST", "/payment-events/razorpay/"+green.String(), forged, nil)

	// The receipt opens for the family and the office, and nobody else.
	receipt := func(c *client) (int, string) {
		req := must(http.NewRequest("GET", srv.URL+"/api/v1/payments/"+i.Payments[0].ID+"/receipt.pdf", nil))
		req.AddCookie(c.cookie)
		res := must(http.DefaultClient.Do(req))
		defer res.Body.Close()
		return res.StatusCode, string(must(io.ReadAll(res.Body)))
	}
	for _, c := range []*client{parent, clerk} {
		if status, body := receipt(c); status != 200 || !strings.HasPrefix(body, "%PDF-") {
			t.Errorf("receipt: %d", status)
		}
	}
	for _, c := range []*client{signIn(t, "teacher"), signIn(t, "admin2"), parentOf(t, mary)} {
		if status, _ := receipt(c); status != 403 && status != 404 {
			t.Errorf("a stranger's receipt: %d", status)
		}
	}
}

// What the accountant's month adds up to must match the balances.
func TestMonthReconciles(t *testing.T) {
	clerk := signIn(t, "accounts")
	var all []struct {
		Kind   string
		Amount int64
	}
	total := func(from, to string) (sum int64) {
		t.Helper()
		all = nil
		clerk.want(200, "GET", "/fee-collections?from="+from+"&to="+to, nil, &all)
		for _, e := range all {
			sum += e.Amount
		}
		return
	}
	want := one[int64](t, `select sum(paid - refunded)::bigint from invoice_balances where school_id = $1`, green)
	if got := total("2026-04-01", "2027-03-31") + total("2026-03-01", "2026-03-31"); got != want || got == 0 {
		t.Errorf("the year's entries come to %d, the balances to %d", got, want)
	}
	april := one[int64](t, `select sum(amount)::bigint from payments where school_id = $1 and received_on between '2026-04-01' and '2026-04-30'`, green)
	if got := total("2026-04-01", "2026-04-30"); got != april {
		t.Errorf("April: %d, want %d", got, april)
	}
	for _, bad := range []string{"from=2026-04-30&to=2026-04-01", "from=x&to=y", "from=2020-01-01&to=2026-01-01"} {
		clerk.want(422, "GET", "/fee-collections?"+bad, nil, nil)
	}
	var dues []struct {
		StudentID string
		Amount    int64
	}
	clerk.want(200, "GET", "/fee-dues", nil, &dues)
	var owed int64
	for _, d := range dues {
		owed += d.Amount
	}
	if want := one[int64](t, `select coalesce(sum(b.balance), 0)::bigint from invoice_balances b join invoices i on i.id = b.id where i.school_id = $1 and b.balance > 0 and i.due_on < $2::text::date`, green, people.Today()); owed != want {
		t.Errorf("dues come to %d, want %d", owed, want)
	}
	theirs := signIn(t, "admin2")
	all = nil
	theirs.want(200, "GET", "/fee-collections?from=2026-04-01&to=2027-03-31", nil, &all)
	if len(all) != 0 {
		t.Error("another school's payments are visible")
	}
}

func TestOverdueReminder(t *testing.T) {
	remind := func(day string) int {
		t.Helper()
		check(sqlc.New(pool).RemindOverdue(t.Context(), day))
		return one[int](t, `select count(*) from notifications where school_id = $1 and key like 'overdue:%'`, green)
	}
	first := remind("2026-11-05")
	if first == 0 {
		t.Fatal("nobody was reminded")
	}
	if again := remind("2026-11-25"); again != first {
		t.Errorf("reminded %d more in the same month", again-first)
	}
	if next := remind("2026-12-01"); next <= first {
		t.Error("no reminder the next month")
	}
}
