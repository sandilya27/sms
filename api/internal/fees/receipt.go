package fees

import (
	"github.com/sandilya27/sms/api/internal/pdf"
)

type Line struct {
	Name   string `json:"name" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a name"`
	Amount int64  `json:"amount" minimum:"1" maximum:"1000000000" doc:"In paise"`
}

// Receipt is copied when a payment is saved, so a new name or address never changes it.
type Receipt struct {
	School      string `json:"school"`
	Address     string `json:"address"`
	Number      string `json:"number"`
	Date        string `json:"date"`
	Student     string `json:"student"`
	AdmissionNo string `json:"admissionNo"`
	Section     string `json:"section"`
	Invoice     string `json:"invoice"`
	Title       string `json:"title"`
	Lines       []Line `json:"lines"`
	Waived      int64  `json:"waived"`
	PaidBefore  int64  `json:"paidBefore"`
	Amount      int64  `json:"amount"`
	Method      string `json:"method"`
	Reference   string `json:"reference"`
	Balance     int64  `json:"balance"`
	ReceivedBy  string `json:"receivedBy"`
}

var methods = map[string]string{"cash": "Cash", "upi": "UPI", "card": "Card", "cheque": "Cheque", "bank_transfer": "Bank transfer", "online": "Paid online"}

// drawReceipt puts two copies on one A4 page, to cut in half.
func drawReceipt(r Receipt, refunded int64, colours string, logo []byte) (*pdf.Doc, error) {
	p, err := pdf.New("Receipt "+r.Number, colours, logo)
	if err != nil {
		return nil, err
	}
	p.AddPage()
	for i, copyFor := range []string{"Family copy", "School copy"} {
		drawCopy(p, r, refunded, copyFor, float64(i)*148.5)
	}
	return p, nil
}

func drawCopy(p *pdf.Doc, r Receipt, refunded int64, copyFor string, top float64) {
	label, value := pdf.Style{Size: 8, Colour: pdf.Soft}, pdf.Style{Size: 10, Bold: true, Colour: pdf.Ink}
	p.Header(top, r.School, r.Address)
	p.Write(pdf.Left, top+45.5, 110, "L", "Fee receipt "+r.Number, pdf.Style{Size: 13, Bold: true, Colour: pdf.Ink})
	p.Write(pdf.Right-60, top+45.5, 60, "R", copyFor, pdf.Style{Size: 9, Colour: pdf.Soft})

	how := methods[r.Method]
	if r.Reference != "" {
		how += ", " + r.Reference
	}
	for i, f := range [][2]string{{"Student", r.Student}, {"Class", pdf.ClassName(r.Section)}, {"Admission no", r.AdmissionNo},
		{"Paid by", how}, {"Date", pdf.Date(r.Date)}, {"Invoice", r.Invoice}} {
		x, room := []float64{pdf.Left, pdf.Left + 80, pdf.Left + 130}[i%3], []float64{76, 46, pdf.Full - 130}[i%3]
		y := top + 53 + float64(i/3)*10.5
		if f[1] == "" {
			f[1] = "–"
		}
		p.Write(x, y, room, "L", f[0], label)
		p.Write(x, y+4.6, room, "L", f[1], value)
	}

	rows := [][2]string{}
	for _, l := range r.Lines {
		rows = append(rows, [2]string{l.Name, Rupees(l.Amount)})
	}
	if r.Waived > 0 {
		rows = append(rows, [2]string{"Concession", Rupees(-r.Waived)})
	}
	if r.PaidBefore > 0 {
		rows = append(rows, [2]string{"Paid earlier", Rupees(-r.PaidBefore)})
	}
	y := top + 73
	p.Box(pdf.Left, y, pdf.Full, 6.5, p.Colour)
	p.Write(pdf.Left+3, y+4.5, 100, "L", r.Title, pdf.Style{Size: 9, Bold: true, Colour: pdf.White})
	p.Write(pdf.Right-43, y+4.5, 40, "R", "Amount", pdf.Style{Size: 9, Bold: true, Colour: pdf.White})
	y += 6.5
	high := min(6, 30/float64(len(rows)))
	body := pdf.Style{Size: min(9.5, high*2), Colour: pdf.Ink}
	for _, row := range rows {
		p.Write(pdf.Left+3, y+high*0.7, 120, "L", row[0], body)
		p.Write(pdf.Right-43, y+high*0.7, 40, "R", row[1], body)
		y += high
		p.Rule(y, pdf.Grey)
	}
	p.Box(pdf.Left, y, pdf.Full, 8, p.Colour.Wash())
	p.Write(pdf.Left+3, y+5.4, 60, "L", "Received", value)
	p.Write(pdf.Right-63, y+5.4, 60, "R", Rupees(r.Amount), pdf.Style{Size: 12, Bold: true, Colour: pdf.Ink})
	y += 13.5
	p.Write(pdf.Left, y, 120, "L", InWords(r.Amount), pdf.Style{Size: 9, Colour: pdf.Ink})
	due := "Nothing left to pay on this invoice"
	if r.Balance > 0 {
		due = "Still to pay on this invoice: " + Rupees(r.Balance)
	}
	p.Write(pdf.Left, y+5, 120, "L", due, pdf.Style{Size: 9, Colour: pdf.Soft})
	if refunded > 0 {
		p.Write(pdf.Left, y+10, 120, "L", "Refunded or returned since: "+Rupees(refunded), pdf.Style{Size: 9, Bold: true, Colour: pdf.Ink})
	}
	p.Dash(pdf.Right-48, top+137, 48)
	by := "Received by " + r.ReceivedBy
	if r.ReceivedBy == "" {
		by = "Paid online, no signature needed"
	}
	p.Write(pdf.Right-48, top+141.5, 48, "L", by, label)
}
