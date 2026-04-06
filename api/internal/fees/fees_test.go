package fees

import (
	"bytes"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

func TestMoney(t *testing.T) {
	for paise, want := range map[int64][2]string{
		100:           {"₹1", "Rupees one only"},
		99_900:        {"₹999", "Rupees nine hundred ninety-nine only"},
		100_050:       {"₹1,000.50", "Rupees one thousand and fifty paise only"},
		12_500_005:    {"₹1,25,000.05", "Rupees one lakh twenty-five thousand and five paise only"},
		1_000_000_000: {"₹1,00,00,000", "Rupees one crore only"},
		11_12_000:     {"₹11,120", "Rupees eleven thousand one hundred twenty only"},
		-12_345_600:   {"-₹1,23,456", ""},
		0:             {"₹0", "Rupees zero only"},
	} {
		if got := Rupees(paise); got != want[0] {
			t.Errorf("%d: %s", paise, got)
		}
		if want[1] != "" && InWords(paise) != want[1] {
			t.Errorf("%d: %s", paise, InWords(paise))
		}
	}
}

func TestMockGateway(t *testing.T) {
	m := mock{"http://localhost:3000", []byte("k")}
	body := []byte(`{"id":"1","amount":5}`)
	good := http.Header{mockSignature: {m.sign("event", body)}}
	if e, err := m.ParseWebhook(good, body); err != nil || e.Amount != 5 {
		t.Fatal(e, err)
	}
	for name, h := range map[string]http.Header{"none": {}, "another key": {mockSignature: {mock{key: []byte("x")}.sign("event", body)}}, "a page's signature": {mockSignature: {m.sign("checkout", body)}}} {
		if _, err := m.ParseWebhook(h, body); err == nil {
			t.Errorf("accepted: %s", name)
		}
	}
	if _, err := m.ParseWebhook(good, []byte(`{"id":"1","amount":6}`)); err == nil {
		t.Error("accepted a changed body")
	}
	want := Checkout{SchoolID: uuid.New(), Amount: 700, Title: "Quarter 1"}
	page, err := m.CreateCheckout(t.Context(), want)
	_, token, _ := strings.Cut(page.URL, "token=")
	if got, open := m.open(token); err != nil || open != nil || got != want {
		t.Fatal(got, open, err)
	}
	if _, err := m.open("x" + token); err == nil {
		t.Error("opened a changed page")
	}
}

// Set RECEIPT_PDF to a path to look at the result.
func TestReceipt(t *testing.T) {
	r := Receipt{School: "Greenfield Public School", Address: "14 Lake Road, Bengaluru, Karnataka, 560034", Number: "RCP-00042", Date: "2026-10-05", Student: "Aarav Nair", AdmissionNo: "G-1001", Section: "5 A",
		Invoice: "INV-00061", Title: "Quarter 2", Lines: []Line{{"Tuition", 1425000}, {"Activities and labs", 120000}, {"परिवहन", 240050}}, Waived: 100000, PaidBefore: 500000, Amount: 1000050, Method: "upi",
		Reference: "612345678901", Balance: 185000, ReceivedBy: "Meera Joshi"}
	many := r
	many.Lines = nil
	for range 8 {
		many.Lines = append(many.Lines, Line{"Something", 100})
	}
	for _, c := range []Receipt{many, r} {
		doc, err := drawReceipt(c, 50000, "bottle", nil)
		if err != nil {
			t.Fatal(err)
		}
		out, err := doc.Bytes()
		if err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("/Count 1")) {
			t.Fatal("not a one-page PDF", err)
		}
		if path := os.Getenv("RECEIPT_PDF"); path != "" {
			if err := os.WriteFile(strings.Replace(path, ".pdf", "-"+string(rune('0'+len(c.Lines)%10))+".pdf", 1), out, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestStatement(t *testing.T) {
	sheet, err := httpapi.NewSheet("x", statementRows([]Entry{{Date: "2026-10-05", Kind: "refund", Student: `=HYPERLINK("x")`, Method: "cash", Amount: -5}, {Student: "Nair, Aarav", Amount: 12345}}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"'=HYPERLINK(""x"")"`, "-0.05\n", `"Nair, Aarav"`, "123.45\n"} {
		if !strings.Contains(string(sheet.Body), want) {
			t.Errorf("%q is missing from\n%s", want, sheet.Body)
		}
	}
}

func TestDayMoneyWasReceived(t *testing.T) {
	for v, ok := range map[string]bool{"2001-02-30": false, "": false, "2999-01-01": false, "2003-01-01": false, people.Today(): true} {
		if (received(v, "") == "") != ok {
			t.Errorf("%q", v)
		}
	}
}
