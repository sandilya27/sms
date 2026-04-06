package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/fees"
	"github.com/sandilya27/sms/api/internal/jobs"
)

// fakeRazorpay answers like Razorpay's payment link API, and remembers the links.
type fakeRazorpay struct {
	sync.Mutex
	links map[string]obj
	down  bool
}

func (f *fakeRazorpay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Lock()
	defer f.Unlock()
	answer := func(status int, body any) { w.WriteHeader(status); _ = json.NewEncoder(w).Encode(body) }
	problem := func(text string) obj {
		return obj{"error": obj{"code": "BAD_REQUEST_ERROR", "description": text}}
	}
	if user, password, _ := r.BasicAuth(); user != "rzp_test_Abc123" || password != "right-secret" {
		answer(401, problem("Authentication failed"))
		return
	}
	switch {
	case f.down:
		answer(500, problem("down"))
	case r.Method == "POST" && r.URL.Path == "/payment_links/":
		var link obj
		_ = json.NewDecoder(r.Body).Decode(&link)
		id := fmt.Sprintf("plink_%d", len(f.links)+1)
		link["id"], link["short_url"], link["status"], link["amount_paid"] = id, "https://rzp.io/i/"+id, "created", 0
		f.links[id] = link
		answer(200, link)
	case r.URL.Path == "/payment_links":
		answer(200, obj{"payment_links": []obj{}})
	default:
		answer(200, f.links[strings.TrimPrefix(r.URL.Path, "/payment_links/")])
	}
}

// A second API, on the same database, that takes real payments.
func withRazorpay(t *testing.T) (*fakeRazorpay, func(*client)) {
	fake := &fakeRazorpay{links: map[string]obj{}}
	gateway := httptest.NewServer(fake)
	t.Cleanup(gateway.Close)
	c, old := cfg, srv
	c.PaymentGateway, c.RazorpayURL = "razorpay", gateway.URL
	_, handler, err := New(c, pool, must(jobs.NewQueue(pool)))
	check(err)
	srv = httptest.NewServer(handler) // the test client uses this one
	oldCfg := cfg
	cfg = c
	t.Cleanup(func() { srv.Close(); srv, cfg = old, oldCfg })
	return fake, func(admin *client) {
		admin.want(204, "PUT", "/payment-account", obj{"keyId": "rzp_test_Abc123", "keySecret": "right-secret", "webhookSecret": "a-long-webhook-secret"}, nil)
	}
}

func TestRazorpay(t *testing.T) {
	fake, connect := withRazorpay(t)
	admin, parent, clerk := signIn(t, "admin"), parentOf(t, green), signIn(t, "accounts")
	id := charge(t, aarav(t, green), 50000)
	pay := "/invoices/" + id + "/checkout"

	parent.want(409, "POST", pay, nil, nil) // not connected yet
	var account struct {
		Connected, Enabled bool
		KeyID, Webhook     string
	}
	for _, who := range []*client{clerk, parent, signIn(t, "principal")} {
		who.want(403, "GET", "/payment-account", nil, nil)
	}
	keys := func(id, secret string) obj {
		return obj{"keyId": id, "keySecret": secret, "webhookSecret": "a-long-webhook-secret"}
	}
	admin.want(422, "PUT", "/payment-account", keys("rzp_test_Abc123", "wrong-secret"), nil)
	admin.want(422, "PUT", "/payment-account", keys("not-a-key", "right-secret"), nil)
	fake.down = true
	admin.want(502, "PUT", "/payment-account", keys("rzp_test_Abc123", "right-secret"), nil)
	fake.down = false
	admin.want(200, "GET", "/payment-account", nil, &account)
	if account.Connected {
		t.Fatal("keys that were never checked got saved")
	}
	connect(admin)
	var raw json.RawMessage
	admin.want(200, "GET", "/payment-account", nil, &raw)
	check(json.Unmarshal(raw, &account))
	if !account.Connected || !account.Enabled || strings.Contains(string(raw), "secret") {
		t.Fatalf("%s", raw)
	}
	if one[bool](t, `select key_secret::text like '%' || encode('right-secret', 'hex') || '%' from payment_accounts where school_id = $1`, green) {
		t.Error("the key is stored as plain text")
	}
	if n := one[int](t, `select count(*) from audit_logs where table_name = 'payment_accounts' and new_row ->> 'key_secret' like '\x%'`); n != 0 {
		t.Error("the audit log holds the key")
	}
	var other struct{ Connected bool }
	signIn(t, "admin2").want(200, "GET", "/payment-account", nil, &other)
	if other.Connected {
		t.Error("another school got this one's account")
	}

	// Two tabs share one page, so a bill can't be paid in both.
	begin := func() (link string) {
		t.Helper()
		var page struct{ URL string }
		parent.want(200, "POST", pay, nil, &page)
		return strings.TrimPrefix(page.URL, "https://rzp.io/i/")
	}
	link := begin()
	if again := begin(); again != link {
		t.Errorf("a second tab got a second page: %s and %s", link, again)
	}
	if l := fake.links[link]; l["amount"] != 50000.0 || l["description"] == "" || strings.Contains(fmt.Sprint(l), "Aarav") {
		t.Errorf("sent to Razorpay: %v", l)
	}

	// Messages, signed over their exact bytes.
	webhook := strings.TrimPrefix(account.Webhook, cfg.WebOrigin+"/api/v1")
	tell := func(path, event, status string, paid int, signature string) int {
		t.Helper()
		l := fake.links[link]
		body := string(must(json.Marshal(obj{"event": event, "payload": obj{
			"payment_link": obj{"entity": obj{"id": link, "reference_id": l["reference_id"], "status": status, "amount": 50000, "amount_paid": paid}},
			"payment":      obj{"entity": obj{"id": "pay_Test1"}}}})))
		if signature == "" {
			h := hmac.New(sha256.New, []byte("a-long-webhook-secret"))
			h.Write([]byte(body))
			signature = hex.EncodeToString(h.Sum(nil))
		}
		req := must(http.NewRequest("POST", srv.URL+"/api/v1"+path, strings.NewReader(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Razorpay-Signature", signature)
		req.Header.Set("X-Razorpay-Event-Id", event+status)
		res := must(http.DefaultClient.Do(req))
		defer res.Body.Close()
		_, _ = io.Copy(io.Discard, res.Body)
		return res.StatusCode
	}
	if s := tell(webhook, "payment_link.paid", "paid", 50000, strings.Repeat("0", 64)); s != 401 {
		t.Errorf("a forged message got %d", s)
	}
	if s := tell("/payment-events/razorpay/"+mary.String(), "payment_link.paid", "paid", 50000, ""); s != 404 {
		t.Errorf("another school's address got %d", s)
	}
	if s := tell(webhook, "payment_link.paid", "paid", 100, ""); s != 409 {
		t.Errorf("the wrong amount got %d", s)
	}
	if s := tell(webhook, "order.paid", "paid", 50000, ""); s != 204 { // refusing it would make Razorpay stop sending
		t.Errorf("a message about something else got %d", s)
	}
	if i := getInvoice(clerk, id); i.Balance != 50000 {
		t.Fatalf("a message that should do nothing did something: %+v", i)
	}
	admin.want(204, "PUT", "/payment-account/enabled", obj{"enabled": false}, nil)
	parent.want(409, "POST", pay, nil, nil)
	for range 2 { // delivered twice, after the school stopped taking payments
		if s := tell(webhook, "payment_link.paid", "paid", 50000, ""); s != 204 {
			t.Fatalf("a good message got %d", s)
		}
	}
	if i := getInvoice(clerk, id); i.Balance != 0 || len(i.Payments) != 1 {
		t.Fatalf("%+v", i)
	}
	admin.want(204, "PUT", "/payment-account/enabled", obj{"enabled": true}, nil)

	// A payment whose message never came is found by asking.
	id = charge(t, aarav(t, green), 7000)
	pay = "/invoices/" + id + "/checkout"
	link = begin()
	fake.links[link]["status"], fake.links[link]["amount_paid"], fake.links[link]["payments"] = "paid", 7000, []obj{{"payment_id": "pay_Lost"}}
	check(fees.CheckOpenPayments(t.Context(), pool, cfg))
	if i := getInvoice(clerk, id); i.Balance != 7000 {
		t.Fatal("asked before the message had time to come")
	}
	must(owner.Exec(t.Context(), `update payment_attempts set created_at = now() - interval '10 minutes' where gateway_id = $1`, link))
	for range 2 {
		check(fees.CheckOpenPayments(t.Context(), pool, cfg))
	}
	if i := getInvoice(clerk, id); i.Balance != 0 || len(i.Payments) != 1 {
		t.Fatalf("%+v", i)
	}

	// If Razorpay is down, the family is told and can try again.
	id = charge(t, aarav(t, green), 900)
	pay = "/invoices/" + id + "/checkout"
	fake.down = true
	parent.want(502, "POST", pay, nil, nil)
	fake.down = false
	begin()
}

func TestHandingOverASchool(t *testing.T) {
	admin, boss, visitor := signIn(t, "admin2"), signIn(t, "owner"), &client{t: t}
	account := func(token, name string) obj {
		return obj{"token": token, "name": name, "password": DemoPassword}
	}
	admins := func() string {
		return one[string](t, `select coalesce(string_agg(u.email, ' ' order by u.email), '') from memberships m join users u on u.id = m.user_id where m.school_id = $1 and m.role = 'school_admin'`, mary)
	}
	admin.want(422, "POST", "/school/hand-over", obj{"email": "Admin2@demo.test"}, nil)
	signIn(t, "principal").want(403, "POST", "/school/hand-over", obj{"email": "x@demo.test"}, nil)
	admin.want(204, "POST", "/school/hand-over", obj{"email": "next@demo.test"}, nil)
	token := openInvitation(t, "next@demo.test")
	var info struct {
		HandsOver string
		Takeover  bool
	}
	visitor.want(200, "POST", "/auth/invitation", obj{"token": token}, &info)
	if info.HandsOver == "" || info.Takeover {
		t.Fatalf("%+v", info)
	}
	admin.want(200, "GET", "/members", nil, nil) // still in charge
	visitor.want(204, "POST", "/auth/invitation/accept", account(token, "Next Head"), nil)
	if a := admins(); a != "next@demo.test" {
		t.Fatalf("admins: %s", a)
	}
	admin.want(403, "GET", "/members", nil, nil)

	// The platform replaces every admin at once. The school can see it coming but not stop it.
	next := &client{t: t}
	next.want(204, "POST", "/auth/login", creds("next@demo.test", DemoPassword), nil)
	next.want(204, "POST", "/school/hand-over", obj{"email": "friend@demo.test"}, nil)
	friend := openInvitation(t, "friend@demo.test")
	path := "/platform/schools/" + mary.String() + "/takeover"
	next.want(403, "POST", path, obj{"email": "trust@demo.test", "reason": "x"}, nil)
	boss.want(422, "POST", path, obj{"email": "trust@demo.test", "reason": " "}, nil)
	boss.want(204, "POST", path, obj{"email": "typo@demo.test", "reason": "The trust asked in writing"}, nil)
	boss.want(204, "DELETE", path, nil, nil)
	boss.want(404, "DELETE", path, nil, nil)
	boss.want(204, "POST", path, obj{"email": "trust@demo.test", "reason": "The trust asked in writing"}, nil)
	var open []struct {
		ID       string
		Email    string
		Takeover bool
	}
	next.want(200, "GET", "/invitations", nil, &open)
	for _, i := range open {
		if i.Takeover {
			next.want(404, "DELETE", "/invitations/"+i.ID, nil, nil)
		}
	}
	token = openInvitation(t, "trust@demo.test")
	visitor.want(200, "POST", "/auth/invitation", obj{"token": token}, &info)
	if !info.Takeover {
		t.Fatalf("%+v", info)
	}
	visitor.want(204, "POST", "/auth/invitation/accept", account(token, "Trust Secretary"), nil)
	if a := admins(); a != "trust@demo.test" {
		t.Fatalf("admins: %s", a)
	}
	next.want(403, "GET", "/members", nil, nil)
	visitor.want(400, "POST", "/auth/invitation/accept", account(friend, "Friend"), nil) // the old admin's way back in
	if n := one[int](t, `select count(*) from audit_logs where school_id = $1 and new_row ->> 'takeover' = 'The trust asked in writing'`, mary); n == 0 {
		t.Error("the reason isn't in the audit log")
	}

	// Put the demo admin back for other tests.
	must(owner.Exec(t.Context(), `update memberships set user_id = (select id from users where email = 'admin2@demo.test') where school_id = $1 and role = 'school_admin'`, mary))
}

func TestReports(t *testing.T) {
	admin, clerk := signIn(t, "admin"), signIn(t, "accounts")
	for _, who := range []string{"teacher", "parent", "staff"} {
		c := signIn(t, who)
		if who == "parent" {
			c = parentOf(t, green)
		}
		for _, path := range []string{"/reports/attendance?from=2026-02-01&to=2026-02-28", "/reports/exams", "/reports/fees?yearId=" + uuid.NewString()} {
			c.want(403, "GET", path, nil, nil)
		}
	}
	clerk.want(403, "GET", "/reports/attendance?from=2026-02-01&to=2026-02-28", nil, nil)

	// Attendance: a small section with known marks, on days no other test uses.
	child := aarav(t, green)
	sec := one[string](t, `select section_id::text from enrollments where student_id = $1 limit 1`, child)
	for day := range 4 {
		status := "present"
		if day > 1 {
			status = "absent"
		}
		must(owner.Exec(t.Context(), `with r as (insert into attendance_registers (school_id, section_id, date, marked_by) select $1, $2, date '2025-06-02' + $3::int, id from users where email = 'admin@demo.test' returning id, date)
insert into student_attendance (school_id, register_id, student_id, date, status) select $1, r.id, $4, r.date, $5 from r`, green, sec, day, child, status))
	}
	var a struct {
		Percent  float64
		Students int
		Sections []struct {
			Percent float64
			Low     int
		}
		Low []struct {
			ID             string
			Days, Attended float64
		}
	}
	period := "?from=2025-06-01&to=2025-06-30"
	admin.want(200, "GET", "/reports/attendance"+period, nil, &a)
	if a.Percent != 50 || a.Students != 1 || len(a.Sections) != 1 || len(a.Low) != 1 || a.Low[0].ID != child || a.Low[0].Attended != 2 || a.Low[0].Days != 4 {
		t.Fatalf("%+v", a)
	}
	admin.want(200, "GET", "/reports/attendance"+period+"&below=50", nil, &a) // exactly 50% is not below it
	if len(a.Low) != 0 {
		t.Errorf("%+v", a.Low)
	}
	admin.want(422, "GET", "/reports/attendance?from=2026-02-28&to=2026-02-01", nil, nil)
	admin.want(422, "GET", "/reports/attendance?from=2024-02-01&to=2026-02-01", nil, nil)

	// Fees: every way of adding them up agrees with the balances.
	type sums struct{ Billed, Waived, Paid, Balance, Overdue int64 }
	var f struct {
		Total    sums
		Sections []sums
		Months   []struct {
			Month              string
			Received, Refunded int64
		}
	}
	year := one[string](t, `select id::text from academic_years where school_id = $1 and name = '2026–27'`, green)
	clerk.want(200, "GET", "/reports/fees?yearId="+year, nil, &f)
	var add sums
	for _, s := range f.Sections {
		add = sums{add.Billed + s.Billed, add.Waived + s.Waived, add.Paid + s.Paid, add.Balance + s.Balance, add.Overdue + s.Overdue}
	}
	if add != f.Total || f.Total.Billed == 0 || f.Total.Billed-f.Total.Waived-f.Total.Paid != f.Total.Balance {
		t.Errorf("fees don't add up: %+v and %+v", add, f.Total)
	}
	if want := one[int64](t, `select coalesce(sum(b.billed), 0)::bigint from invoices i join invoice_balances b on b.id = i.id join fee_structures s on s.id = i.structure_id where s.year_id = $1`, year); f.Total.Billed < want {
		t.Errorf("billed %d, but the year's fees alone are %d", f.Total.Billed, want)
	}
	for _, m := range f.Months {
		if want := one[int64](t, `select coalesce(sum(amount), 0)::bigint from payments where school_id = $1 and to_char(received_on, 'YYYY-MM') = $2`, green, m.Month); m.Received != want {
			t.Errorf("%s: %d, want %d", m.Month, m.Received, want)
		}
	}

	// Exams: from the report cards as published.
	var exams []struct{ ID, Name string }
	admin.want(200, "GET", "/reports/exams", nil, &exams)
	if len(exams) == 0 {
		t.Fatal("no published exam")
	}
	var e struct {
		Students, Passed int
		Average          float64
		Sections         []struct{ Students, Passed int }
		Subjects         []struct{ Sat, Absent, Passed int }
		Grades           []struct{ Students int }
	}
	admin.want(200, "GET", "/reports/exams/"+exams[0].ID, nil, &e)
	students, passed, graded := 0, 0, 0
	for _, s := range e.Sections {
		students, passed = students+s.Students, passed+s.Passed
	}
	for _, g := range e.Grades {
		graded += g.Students
	}
	want := one[float64](t, `select round(avg((data ->> 'percent')::numeric), 1)::float8 from report_cards where exam_id = $1`, exams[0].ID)
	if students != e.Students || passed != e.Passed || graded != e.Students || e.Average < want-0.11 || e.Average > want+0.11 {
		t.Errorf("%+v, average should be %v", e, want)
	}

	// Files open, and another school's numbers never appear.
	sheet := func(c *client, path string) string {
		req := must(http.NewRequest("GET", srv.URL+"/api/v1"+path, nil))
		req.AddCookie(c.cookie)
		res := must(http.DefaultClient.Do(req))
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
		return string(must(io.ReadAll(res.Body)))
	}
	if s := sheet(admin, "/reports/attendance.csv"+period); !strings.Contains(s, "Aarav Nair,4,2,2,0,0,50") {
		t.Error(s)
	}
	if s := sheet(clerk, "/reports/fees.csv?yearId="+year); !strings.Contains(s, "Aarav Nair") {
		t.Error("Aarav is missing from the fee file")
	}
	if s := sheet(admin, "/reports/exams/"+exams[0].ID+"/file.csv"); strings.Count(s, "\n") != len(e.Subjects)+1 {
		t.Error(s)
	}
	stranger := signIn(t, "admin2")
	if s := sheet(stranger, "/reports/fees.csv?yearId="+year) + sheet(stranger, "/reports/exams/"+exams[0].ID+"/file.csv"); strings.Count(s, "\n") != 2 {
		t.Errorf("another school saw: %s", s)
	}
}
