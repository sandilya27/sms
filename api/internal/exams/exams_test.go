package exams

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"
	"testing"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
)

func f(v float64) *float64 { return &v }

func TestResult(t *testing.T) {
	for _, c := range []struct {
		name             string
		rows             []sqlc.ListResultMarksRow
		percent          float64
		grade            string
		passed, complete bool
	}{
		{"everything counted", []sqlc.ListResultMarksRow{{MaxMarks: 80, InternalMax: 20, Score: f(71), Internal: f(20)}, {MaxMarks: 100, Score: f(91)}}, 91, "A1", true, true},
		{"just under a grade", []sqlc.ListResultMarksRow{{MaxMarks: 200, Score: f(181.5)}}, 90.8, "A2", true, true},
		{"grade follows the rounded percentage", []sqlc.ListResultMarksRow{{MaxMarks: 1000, Score: f(909.5)}}, 91, "A1", true, true},
		{"one failed subject", []sqlc.ListResultMarksRow{{MaxMarks: 100, Score: f(100)}, {MaxMarks: 100, Score: f(32.5)}}, 66.3, "B2", false, true},
		{"exactly the pass mark", []sqlc.ListResultMarksRow{{MaxMarks: 100, Score: f(33)}}, 33, "D", true, true},
		{"absent keeps internal marks", []sqlc.ListResultMarksRow{{MaxMarks: 80, InternalMax: 20, Absent: true, Internal: f(18)}}, 18, "E", false, true},
		{"missing marks are left out of the total", []sqlc.ListResultMarksRow{{MaxMarks: 100, Score: f(80)}, {MaxMarks: 100}}, 80, "B1", false, false},
		{"missing internal marks", []sqlc.ListResultMarksRow{{MaxMarks: 80, InternalMax: 20, Score: f(80)}}, 0, "", false, false},
	} {
		r := defaultScale.result(c.rows)
		if r.Percent != c.percent || r.Grade != c.grade || r.Passed != c.passed || r.Complete != c.complete {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
}

func TestPapers(t *testing.T) {
	paper := func(subject byte, date, from, to string) PaperInput {
		return PaperInput{SubjectID: [16]byte{subject}, MaxMarks: 80, Date: date, StartsAt: from, EndsAt: to}
	}
	for name, c := range map[string]struct {
		papers []PaperInput
		bad    int
	}{
		"fine":              {[]PaperInput{paper(1, "2026-09-07", "09:00", "11:00"), paper(2, "2026-09-07", "11:00", "13:00"), paper(3, "", "", "")}, 0},
		"overlap":           {[]PaperInput{paper(1, "2026-09-07", "09:00", "11:00"), paper(2, "2026-09-07", "10:59", "13:00")}, 1},
		"same subject":      {[]PaperInput{paper(1, "", "", ""), paper(1, "2026-09-07", "09:00", "11:00")}, 1},
		"no time":           {[]PaperInput{paper(1, "2026-09-07", "", "")}, 1},
		"outside year":      {[]PaperInput{paper(1, "2027-04-01", "09:00", "11:00")}, 1},
		"not a date":        {[]PaperInput{paper(1, "2026-09-31", "09:00", "11:00")}, 1},
		"ends before start": {[]PaperInput{paper(1, "2026-09-07", "11:00", "09:00")}, 1},
	} {
		if bad := checkPapers(c.papers, "2026-04-01", "2027-03-31"); len(bad) != c.bad {
			t.Errorf("%s: %v", name, bad)
		}
	}
}

// Set REPORT_CARD_PDF to a path to look at the result.
func TestDrawCards(t *testing.T) {
	logo := image.NewRGBA64(image.Rect(0, 0, 90, 60)) // 16 bits a colour
	for i := range 90 * 60 {
		logo.Set(i%90, i/90, color.NRGBA{200, uint8(i % 90 * 2), 40, 255})
	}
	var file bytes.Buffer
	if err := png.Encode(&file, logo); err != nil {
		t.Fatal(err)
	}
	card := func(student string, subjects int) Card {
		rows := []sqlc.ListResultMarksRow{}
		for i := range subjects {
			rows = append(rows, sqlc.ListResultMarksRow{Subject: []string{"English", "हिन्दी", "Mathematics", "Science", "Social Studies"}[i%5], MaxMarks: 80, InternalMax: 20, Score: f(float64(20 + i*13%60)), Internal: f(17.5)})
		}
		return Card{School: "Greenfield Public School", Address: "14 Lake Road, Bengaluru, Karnataka, 560034", Exam: "Half-yearly", Year: "2026–27", Section: "5 A",
			Student: student, AdmissionNo: "G-1001", DateOfBirth: "2015-08-14", Guardians: "Sunita Nair, Suresh Nair", ClassTeacher: "Daniel Roy", Result: defaultScale.result(rows),
			Days: 118, Attended: 111, Remark: "Reads widely and asks good questions. बहुत अच्छा काम। Practise long division at home before the next term, and keep the science notebook up to date.", IssuedOn: "2026-10-05", Scale: defaultScale}
	}
	cards := []Card{card("Aarav Nair", 5), card("श्री कृष्ण त्रिपाठी", 8), card("ശ്രീ കൃഷ്ണൻ 😀 R\nNair", 30)}
	out, err := draw(cards, "bottle", file.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("/Count "+strconv.Itoa(len(cards)))) {
		t.Fatal("not a PDF with one page for each card")
	}
	if path := os.Getenv("REPORT_CARD_PDF"); path != "" {
		if err := os.WriteFile(path, out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := draw(cards[:1], "#ffee00", nil); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkSection(b *testing.B) {
	cards := make([]Card, 60)
	for i := range cards {
		cards[i] = Card{Student: "Aarav Nair", Result: defaultScale.result([]sqlc.ListResultMarksRow{{Subject: "English", MaxMarks: 100, Score: f(80)}}), Scale: defaultScale}
	}
	for b.Loop() {
		if _, err := draw(cards, "navy", nil); err != nil {
			b.Fatal(err)
		}
	}
}

func draw(cards []Card, colours string, logo []byte) ([]byte, error) {
	p, err := drawCards(cards, colours, logo)
	if err != nil {
		return nil, err
	}
	return p.Bytes()
}
