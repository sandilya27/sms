package exams

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"codeberg.org/go-pdf/fpdf"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
)

// Noto Sans, under the Open Font License in fonts/OFL.txt.
//
//go:embed fonts/*.ttf
var fontFiles embed.FS

// scripts are the Indian writing systems, by the first letter of their Unicode block.
// Each block is 128 letters long.
// shortcut: names in Urdu or other scripts print as empty boxes; add a font here when a school needs one.
var scripts = map[rune]string{
	0x0900: "Devanagari", 0x0980: "Bengali", 0x0A00: "Gurmukhi", 0x0A80: "Gujarati", 0x0B00: "Oriya",
	0x0B80: "Tamil", 0x0C00: "Telugu", 0x0C80: "Kannada", 0x0D00: "Malayalam",
}

var loadFonts = sync.OnceValues(func() (map[rune]*font.Font, error) {
	out := map[rune]*font.Font{}
	for block, name := range scripts {
		file, err := fontFiles.ReadFile("fonts/NotoSans" + name + ".ttf")
		if err != nil {
			return nil, err
		}
		face, err := font.ParseTTF(bytes.NewReader(file))
		if err != nil {
			return nil, err
		}
		out[block] = face.Font
	}
	return out, nil
})

const (
	left, right = 16.0, 194.0 // millimetres on A4
	width       = right - left
	mm          = 25.4 / 72 // one point
)

// The same colours as web/src/app/globals.css.
var presets = map[string]string{"bottle": "#0b5d43", "maroon": "#7d1a33", "navy": "#1f3a70", "royal": "#2348b5", "plum": "#64286f", "teal": "#0b5f6a", "rust": "#8e3b17", "slate": "#35506b"}

type rgb struct{ r, g, b int }

var (
	ink   = rgb{28, 32, 36}
	soft  = rgb{92, 98, 105}
	rule  = rgb{205, 209, 213}
	white = rgb{255, 255, 255}
)

// schoolColour is the school's own colour, darkened until white text is easy to read on it.
func schoolColour(name string) rgb {
	hex := presets[name]
	if hex == "" {
		hex = name
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return ink
	}
	c := rgb{int(n >> 16), int(n >> 8 & 255), int(n & 255)}
	for 299*c.r+587*c.g+114*c.b > 110_000 {
		c = rgb{c.r * 9 / 10, c.g * 9 / 10, c.b * 9 / 10}
	}
	return c
}

func (c rgb) wash() rgb { // a light tint
	return rgb{255 - (255-c.r)/12, 255 - (255-c.g)/12, 255 - (255-c.b)/12}
}

// page draws text in any Indian script. Latin text goes in as real letters. The others need
// their letters joined and reordered first, so they are drawn as outlines.
type page struct {
	*fpdf.Fpdf
	faces  map[rune]*font.Face
	shaper shaping.HarfbuzzShaper
}

type style struct {
	size   float64
	bold   bool
	colour rgb
}

type run struct {
	text  string
	face  *font.Face // nil for Latin
	block rune
}

func (p *page) runs(s string) []run {
	var out []run
	for _, r := range s {
		block := r &^ 0x7f
		face := p.faces[block]
		if r > 0xffff || unicode.IsControl(r) {
			r = ' ' // outside what the PDF writer can hold
		}
		if n := len(out); n > 0 {
			last := &out[n-1]
			// Spaces and joiners stay with the script around them.
			joins := r == ' ' || r == '\u200c' || r == '\u200d'
			if last.block == block || joins || face == nil && last.face == nil {
				last.text += string(r)
				continue
			}
		}
		if face == nil {
			block = 0
		}
		out = append(out, run{string(r), face, block})
	}
	return out
}

func (p *page) shape(r run, size float64) shaping.Output {
	text := []rune(r.text)
	return p.shaper.Shape(shaping.Input{Text: text, RunEnd: len(text), Direction: di.DirectionLTR, Face: r.face,
		Size: fixed.Int26_6(size * 64), Script: language.LookupScript(text[0]), Language: "en"})
}

func (p *page) use(s style) {
	weight := ""
	if s.bold {
		weight = "B"
	}
	p.SetFont("noto", weight, s.size)
	p.SetTextColor(s.colour.r, s.colour.g, s.colour.b)
	p.SetFillColor(s.colour.r, s.colour.g, s.colour.b)
}

func (p *page) width(text string, s style) (w float64) {
	p.use(s)
	for _, r := range p.runs(text) {
		if r.face == nil {
			w += p.GetStringWidth(r.text)
		} else {
			w += float64(p.shape(r, s.size).Advance) / 64 * mm
		}
	}
	return w
}

// text writes on the line at y, shrinking if it is wider than room. align is "L", "C" or "R" within the room.
func (p *page) text(x, y, room float64, align, text string, s style) {
	w := p.width(text, s)
	if w > room {
		s.size *= room / w
		w = room
	}
	switch align {
	case "C":
		x += (room - w) / 2
	case "R":
		x += room - w
	}
	p.use(s)
	for _, r := range p.runs(text) {
		if r.face == nil {
			p.Text(x, y, r.text)
			x += p.GetStringWidth(r.text)
			continue
		}
		shaped, scale := p.shape(r, s.size), s.size*mm/float64(r.face.Upem())
		for _, g := range shaped.Glyphs {
			ox, oy := x+float64(g.XOffset)/64*mm, y-float64(g.YOffset)/64*mm
			outline, _ := r.face.GlyphDataOutline(g.GlyphID)
			at := func(q opentype.SegmentPoint) (float64, float64) {
				return ox + float64(q.X)*scale, oy - float64(q.Y)*scale
			}
			for _, step := range outline.Segments {
				ax, ay := at(step.Args[0])
				bx, by := at(step.Args[1])
				cx, cy := at(step.Args[2])
				switch step.Op {
				case opentype.SegmentOpMoveTo:
					p.MoveTo(ax, ay)
				case opentype.SegmentOpLineTo:
					p.LineTo(ax, ay)
				case opentype.SegmentOpQuadTo:
					p.CurveTo(ax, ay, bx, by)
				case opentype.SegmentOpCubeTo:
					p.CurveBezierCubicTo(ax, ay, bx, by, cx, cy)
				}
			}
			if len(outline.Segments) > 0 {
				p.DrawPath("f")
			}
			x += float64(g.Advance) / 64 * mm
		}
	}
}

func (p *page) wrap(text string, room float64, s style) (lines []string) {
	line := ""
	for _, word := range strings.Fields(text) {
		if next := strings.TrimSpace(line + " " + word); line == "" || p.width(next, s) <= room {
			line = next
		} else {
			lines, line = append(lines, line), word
		}
	}
	return append(lines, line)
}

func (p *page) box(x, y, w, h float64, c rgb) {
	p.SetFillColor(c.r, c.g, c.b)
	p.Rect(x, y, w, h, "F")
}

func (p *page) line(y float64, c rgb) {
	p.SetDrawColor(c.r, c.g, c.b)
	p.Line(left, y, right, y)
}

func number(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func mark(f *float64) string {
	if f == nil {
		return "–"
	}
	return number(*f)
}

func showDate(iso string) string {
	d, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return d.Format("2 Jan 2006")
}

func className(section string) string {
	if section != "" && section[0] >= '0' && section[0] <= '9' {
		return "Class " + section
	}
	return section
}

// drawCards makes one A4 page for each card.
func drawCards(cards []Card, colours string, logo []byte) ([]byte, error) {
	fonts, err := loadFonts()
	if err != nil {
		return nil, err
	}
	p := &page{Fpdf: fpdf.New("P", "mm", "A4", ""), faces: map[rune]*font.Face{}}
	for block, f := range fonts {
		p.faces[block] = font.NewFace(f) // a Face can't be shared between requests, its Font can
	}
	for weight, name := range map[string]string{"": "NotoSans", "B": "NotoSans-SemiBold"} {
		file, err := fontFiles.ReadFile("fonts/" + name + ".ttf")
		if err != nil {
			return nil, err
		}
		p.AddUTF8FontFromBytes("noto", weight, file)
	}
	p.SetAutoPageBreak(false, 0)
	p.SetTitle("Report card", true)
	p.SetLineWidth(0.2)
	crest := 0.0 // the logo's width for a height of 20 mm
	if len(logo) > 0 {
		img, err := png.Decode(bytes.NewReader(logo))
		if err != nil {
			return nil, err
		}
		// The PDF writer takes only 8 bits a colour.
		plain := image.NewNRGBA(img.Bounds())
		draw.Draw(plain, plain.Bounds(), img, img.Bounds().Min, draw.Src)
		var file bytes.Buffer
		if err := png.Encode(&file, plain); err != nil {
			return nil, err
		}
		p.RegisterImageOptionsReader("logo", fpdf.ImageOptions{ImageType: "PNG"}, &file)
		crest = min(40, 20*float64(plain.Bounds().Dx())/float64(plain.Bounds().Dy()))
	}
	for _, c := range cards {
		p.AddPage()
		p.card(c, schoolColour(colours), crest)
	}
	var out bytes.Buffer
	err = p.Output(&out)
	return out.Bytes(), err
}

func (p *page) card(c Card, colour rgb, crest float64) {
	label := style{8, false, soft}
	value := style{10, true, ink}

	p.box(0, 0, 210, 5, colour)
	x := left
	if crest > 0 {
		p.ImageOptions("logo", left, 13, crest, 0, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		x += crest + 5
	}
	p.text(x, 21, right-x, "L", c.School, style{17, true, colour})
	p.text(x, 27, right-x, "L", c.Address, style{9, false, soft})
	p.line(37, colour)
	p.text(left, 47, 120, "L", "Report card: "+c.Exam, style{14, true, ink})
	p.text(right-50, 47, 50, "R", c.Year, style{11, false, soft})

	facts := [][2]string{{"Student", c.Student}, {"Class", className(c.Section)}, {"Admission no", c.AdmissionNo},
		{"Parents or guardians", c.Guardians}, {"Class teacher", c.ClassTeacher}, {"Date of birth", showDate(c.DateOfBirth)}}
	columns := []float64{left, left + 80, left + 137}
	rooms := []float64{76, 53, width - 137}
	for i, f := range facts {
		x, y := columns[i%3], 57+float64(i/3)*12
		p.text(x, y, rooms[i%3], "L", f[0], label)
		if f[1] == "" {
			f[1] = "–"
		}
		p.text(x, y+5, rooms[i%3], "L", f[1], value)
	}

	internal := false
	for _, s := range c.Subjects {
		internal = internal || s.InternalMax > 0
	}
	ends := []float64{left + 98, left + 126, left + 154, right - 3} // where each number column ends
	heads := []string{"Exam", "Internal", "Total", "Grade"}
	numbers := func(y float64, cells []string, s style) {
		for i, cell := range cells {
			if i != 1 || internal {
				p.text(ends[i]-26, y, 26, "R", cell, s)
			}
		}
	}
	y := 83.0
	p.box(left, y, width, 8, colour)
	p.text(left+3, y+5.4, 60, "L", "Subject", style{9, true, white})
	numbers(y+5.4, heads, style{9, true, white})
	y += 8
	high := min(8.5, 92/float64(len(c.Subjects))) // up to 30 subjects still fit
	body := style{min(10, high*2), false, ink}
	for _, s := range c.Subjects {
		base := y + high*0.66
		p.text(left+3, base, 66, "L", s.Subject, body)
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
		p.line(y, rule)
	}
	p.box(left, y, width, 9, colour.wash())
	p.text(left+3, y+6, 60, "L", "Total", value)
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
		at, room := []float64{left, left + 36, left + 88}[i], []float64{32, 48, width - 88}[i]
		p.text(at, y, room, "L", f[0], label)
		p.text(at, y+5.5, room, "L", f[1], style{11, true, ink})
	}
	y += 15
	p.text(left, y, width, "L", "Class teacher's remark", label)
	remark := style{10, false, ink}
	for _, l := range p.wrap(c.Remark, width, remark) {
		y += 5.5
		p.text(left, y, width, "L", l, remark)
	}

	for i, who := range []string{"Class teacher", "Principal", "Parent or guardian"} {
		at := left + float64(i)*(width/3)
		p.SetDrawColor(soft.r, soft.g, soft.b)
		p.Line(at, 262, at+48, 262)
		p.text(at, 267, 48, "L", who, label)
	}
	key := []string{}
	for i, b := range c.Scale.Bands {
		if i == 0 {
			key = append(key, b.Name+" from "+number(b.From)+"%")
		} else {
			key = append(key, b.Name+" "+number(b.From)+"%")
		}
	}
	p.line(275, rule)
	p.text(left, 280, width, "L", "Grades: "+strings.Join(key, ", ")+". Pass mark "+strconv.Itoa(int(c.Scale.PassPercent))+"% in each subject.", style{7.5, false, soft})
	p.text(left, 285, width, "L", "Issued on "+showDate(c.IssuedOn), style{7.5, false, soft})
}
