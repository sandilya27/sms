package payroll

import (
	"strconv"

	"github.com/sandilya27/sms/api/internal/fees"
	"github.com/sandilya27/sms/api/internal/pdf"
)

type PayLine struct {
	Kind   string `json:"kind" enum:"earning,deduction"`
	Name   string `json:"name" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a name"`
	Amount int64  `json:"amount" minimum:"1" maximum:"1000000000" doc:"In paise"`
}

// Slip is copied when a month is approved, so a new name, job or salary never changes it.
type Slip struct {
	School     string    `json:"school"`
	Address    string    `json:"address"`
	Month      string    `json:"month"`
	Name       string    `json:"name"`
	EmployeeNo string    `json:"employeeNo"`
	JobTitle   string    `json:"jobTitle"`
	Days       int32     `json:"days"`
	UnpaidDays float64   `json:"unpaidDays"`
	Lines      []PayLine `json:"lines"`
	Earned     int64     `json:"earned"`
	Deducted   int64     `json:"deducted"`
	Net        int64     `json:"net"`
}

func days(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

func drawSlip(s Slip, paidOn, colours string, logo []byte) (*pdf.Doc, error) {
	month := monthName(s.Month)
	p, err := pdf.New("Payslip "+month, colours, logo)
	if err != nil {
		return nil, err
	}
	p.AddPage()
	label, value := pdf.Style{Size: 8, Colour: pdf.Soft}, pdf.Style{Size: 10, Bold: true, Colour: pdf.Ink}
	body, white := pdf.Style{Size: 9.5, Colour: pdf.Ink}, pdf.Style{Size: 9, Bold: true, Colour: pdf.White}
	p.Header(0, s.School, s.Address)
	p.Write(pdf.Left, 45.5, 110, "L", "Payslip for "+month, pdf.Style{Size: 13, Bold: true, Colour: pdf.Ink})
	paid := "Not paid yet"
	if paidOn != "" {
		paid = pdf.Date(paidOn)
	}
	for i, f := range [][2]string{{"Name", s.Name}, {"Job", s.JobTitle}, {"Staff no", s.EmployeeNo},
		{"Days in the month", strconv.Itoa(int(s.Days))}, {"Days paid", days(float64(s.Days) - s.UnpaidDays)}, {"Paid on", paid}} {
		x, room := []float64{pdf.Left, pdf.Left + 80, pdf.Left + 130}[i%3], []float64{76, 46, pdf.Full - 130}[i%3]
		y := 55 + float64(i/3)*11.5
		if f[1] == "" {
			f[1] = "–"
		}
		p.Write(x, y, room, "L", f[0], label)
		p.Write(x, y+4.8, room, "L", f[1], value)
	}

	// Earnings on the left, deductions on the right, the way payslips are usually read.
	const gap = 6.0
	wide, top, bottom := (pdf.Full-gap)/2, 80.0, 0.0
	for i, side := range []struct {
		title, kind, total string
		amount             int64
	}{{"Earnings", "earning", "Total earnings", s.Earned}, {"Deductions", "deduction", "Total deductions", s.Deducted}} {
		x, y := pdf.Left+float64(i)*(wide+gap), top
		p.Box(x, y, wide, 7, p.Colour)
		p.Write(x+3, y+4.8, wide-6, "L", side.title, white)
		y += 7
		row := func(name string, amount int64, s pdf.Style) {
			p.Write(x+3, y+4.8, wide-40, "L", name, s)
			p.Write(x+wide-38, y+4.8, 35, "R", fees.Rupees(amount), s)
			y += 7
		}
		for _, l := range s.Lines {
			if l.Kind == side.kind {
				row(l.Name, l.Amount, body)
			}
		}
		row(side.total, side.amount, value)
		bottom = max(bottom, y)
	}
	y := bottom + 5
	p.Box(pdf.Left, y, pdf.Full, 11, p.Colour.Wash())
	p.Write(pdf.Left+3, y+7.2, 60, "L", "Take-home pay", value)
	p.Write(pdf.Right-63, y+7.2, 60, "R", fees.Rupees(s.Net), pdf.Style{Size: 13, Bold: true, Colour: pdf.Ink})
	p.Write(pdf.Left, y+17, pdf.Full, "L", fees.InWords(s.Net), pdf.Style{Size: 9, Colour: pdf.Ink})
	p.Write(pdf.Left, y+25, pdf.Full, "L", "Made by the school's computer, so it needs no signature.", label)
	return p, nil
}
