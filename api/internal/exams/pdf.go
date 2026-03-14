package exams

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sandilya27/sms/api/internal/pdf"
)

func number(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func mark(f *float64) string {
	if f == nil {
		return "–"
	}
	return number(*f)
}

// drawCards makes one A4 page for each card.
func drawCards(cards []Card, colours string, logo []byte) (*pdf.Doc, error) {
	p, err := pdf.New("Report card", colours, logo)
	if err != nil {
		return nil, err
	}
	for _, c := range cards {
		p.AddPage()
		drawCard(p, c)
	}
	return p, nil
}

func drawCard(p *pdf.Doc, c Card) {
	label := pdf.Style{Size: 8, Colour: pdf.Soft}
	value := pdf.Style{Size: 10, Bold: true, Colour: pdf.Ink}

	p.Header(0, c.School, c.Address)
	p.Write(pdf.Left, 47, 120, "L", "Report card: "+c.Exam, pdf.Style{Size: 14, Bold: true, Colour: pdf.Ink})
	p.Write(pdf.Right-50, 47, 50, "R", c.Year, pdf.Style{Size: 11, Colour: pdf.Soft})

	facts := [][2]string{{"Student", c.Student}, {"Class", pdf.ClassName(c.Section)}, {"Admission no", c.AdmissionNo},
		{"Parents or guardians", c.Guardians}, {"Class teacher", c.ClassTeacher}, {"Date of birth", pdf.Date(c.DateOfBirth)}}
	columns := []float64{pdf.Left, pdf.Left + 80, pdf.Left + 137}
	rooms := []float64{76, 53, pdf.Full - 137}
	for i, f := range facts {
		x, y := columns[i%3], 57+float64(i/3)*12
		p.Write(x, y, rooms[i%3], "L", f[0], label)
		if f[1] == "" {
			f[1] = "–"
		}
		p.Write(x, y+5, rooms[i%3], "L", f[1], value)
	}

	internal := false
	for _, s := range c.Subjects {
		internal = internal || s.InternalMax > 0
	}
	ends := []float64{pdf.Left + 98, pdf.Left + 126, pdf.Left + 154, pdf.Right - 3} // where each number column ends
	heads := []string{"Exam", "Internal", "Total", "Grade"}
	numbers := func(y float64, cells []string, s pdf.Style) {
		for i, cell := range cells {
			if i != 1 || internal {
				p.Write(ends[i]-26, y, 26, "R", cell, s)
			}
		}
	}
	y := 83.0
	p.Box(pdf.Left, y, pdf.Full, 8, p.Colour)
	p.Write(pdf.Left+3, y+5.4, 60, "L", "Subject", pdf.Style{Size: 9, Bold: true, Colour: pdf.White})
	numbers(y+5.4, heads, pdf.Style{Size: 9, Bold: true, Colour: pdf.White})
	y += 8
	high := min(8.5, 92/float64(len(c.Subjects))) // up to 30 subjects still fit
	body := pdf.Style{Size: min(10, high*2), Colour: pdf.Ink}
	for _, s := range c.Subjects {
		base := y + high*0.66
		p.Write(pdf.Left+3, base, 66, "L", s.Subject, body)
		exam := mark(s.Score) + " / " + strconv.Itoa(int(s.MaxMarks))
		if s.Absent {
			exam = "Absent"
		}
		part := "–"
		if s.InternalMax > 0 {
			part = mark(s.Internal) + " / " + strconv.Itoa(int(s.InternalMax))
		}
		numbers(base, []string{exam, part, number(s.Total) + " / " + strconv.Itoa(int(s.MaxMarks+s.InternalMax)), s.Grade}, body)
		y += high
		p.Rule(y, pdf.Grey)
	}
	p.Box(pdf.Left, y, pdf.Full, 9, p.Colour.Wash())
	p.Write(pdf.Left+3, y+6, 60, "L", "Total", value)
	numbers(y+6, []string{"", "", number(c.Total) + " / " + strconv.Itoa(int(c.OutOf)), c.Grade}, value)
	y += 18

	result := "Passed every subject"
	if !c.Passed {
		again := []string{}
		for _, s := range c.Subjects {
			if !s.Passed {
				again = append(again, s.Subject)
			}
		}
		result = "Needs to improve in " + strings.Join(again, ", ")
	}
	attended := "–"
	if c.Days > 0 {
		attended = fmt.Sprintf("%s of %d days (%.0f%%)", number(c.Attended), c.Days, c.Attended/float64(c.Days)*100)
	}
	for i, f := range [][2]string{{"Percentage", number(c.Percent) + "%"}, {"Attendance", attended}, {"Result", result}} {
		at, room := []float64{pdf.Left, pdf.Left + 36, pdf.Left + 88}[i], []float64{32, 48, pdf.Full - 88}[i]
		p.Write(at, y, room, "L", f[0], label)
		p.Write(at, y+5.5, room, "L", f[1], pdf.Style{Size: 11, Bold: true, Colour: pdf.Ink})
	}
	y += 15
	p.Write(pdf.Left, y, pdf.Full, "L", "Class teacher's remark", label)
	remark := pdf.Style{Size: 10, Colour: pdf.Ink}
	for _, l := range p.Wrap(c.Remark, pdf.Full, remark) {
		y += 5.5
		p.Write(pdf.Left, y, pdf.Full, "L", l, remark)
	}

	for i, who := range []string{"Class teacher", "Principal", "Parent or guardian"} {
		at := pdf.Left + float64(i)*(pdf.Full/3)
		p.Dash(at, 262, 48)
		p.Write(at, 267, 48, "L", who, label)
	}
	key := []string{}
	for i, b := range c.Scale.Bands {
		if i == 0 {
			key = append(key, b.Name+" from "+number(b.From)+"%")
		} else {
			key = append(key, b.Name+" "+number(b.From)+"%")
		}
	}
	p.Rule(275, pdf.Grey)
	p.Write(pdf.Left, 280, pdf.Full, "L", "Grades: "+strings.Join(key, ", ")+". Pass mark "+strconv.Itoa(int(c.Scale.PassPercent))+"% in each subject.", pdf.Style{Size: 7.5, Colour: pdf.Soft})
	p.Write(pdf.Left, 285, pdf.Full, "L", "Issued on "+pdf.Date(c.IssuedOn), pdf.Style{Size: 7.5, Colour: pdf.Soft})
}
