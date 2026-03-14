// Package pdf draws printed pages with a school's logo, in English and Indian scripts.
package pdf

import (
	"bytes"
	"embed"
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
	Left, Right = 16.0, 194.0 // millimetres on A4
	Full        = Right - Left
	mm          = 25.4 / 72 // one point
)

// The same colours as web/src/app/globals.css.
var presets = map[string]string{"bottle": "#0b5d43", "maroon": "#7d1a33", "navy": "#1f3a70", "royal": "#2348b5", "plum": "#64286f", "teal": "#0b5f6a", "rust": "#8e3b17", "slate": "#35506b"}

type RGB struct{ r, g, b int }

var (
	Ink   = RGB{28, 32, 36}
	Soft  = RGB{92, 98, 105}
	Grey  = RGB{205, 209, 213}
	White = RGB{255, 255, 255}
)

// schoolColour is the school's own colour, darkened until white text is easy to read on it.
func schoolColour(name string) RGB {
	hex := presets[name]
	if hex == "" {
		hex = name
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return Ink
	}
	c := RGB{int(n >> 16), int(n >> 8 & 255), int(n & 255)}
	for 299*c.r+587*c.g+114*c.b > 110_000 {
		c = RGB{c.r * 9 / 10, c.g * 9 / 10, c.b * 9 / 10}
	}
	return c
}

func (c RGB) Wash() RGB { // a light tint
	return RGB{255 - (255-c.r)/12, 255 - (255-c.g)/12, 255 - (255-c.b)/12}
}

// Doc draws text in any Indian script. Latin text goes in as real letters. The others need
// their letters joined and reordered first, so they are drawn as outlines.
type Doc struct {
	*fpdf.Fpdf
	faces  map[rune]*font.Face
	shaper shaping.HarfbuzzShaper
	Colour RGB
	crest  float64 // the logo's width for a height of 20 mm
}

type Style struct {
	Size   float64
	Bold   bool
	Colour RGB
}

type run struct {
	text  string
	face  *font.Face // nil for Latin
	block rune
}

func (p *Doc) runs(s string) []run {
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

func (p *Doc) shape(r run, size float64) shaping.Output {
	text := []rune(r.text)
	return p.shaper.Shape(shaping.Input{Text: text, RunEnd: len(text), Direction: di.DirectionLTR, Face: r.face,
		Size: fixed.Int26_6(size * 64), Script: language.LookupScript(text[0]), Language: "en"})
}

func (p *Doc) use(s Style) {
	weight := ""
	if s.Bold {
		weight = "B"
	}
	p.SetFont("noto", weight, s.Size)
	p.SetTextColor(s.Colour.r, s.Colour.g, s.Colour.b)
	p.SetFillColor(s.Colour.r, s.Colour.g, s.Colour.b)
}

func (p *Doc) Width(text string, s Style) (w float64) {
	p.use(s)
	for _, r := range p.runs(text) {
		if r.face == nil {
			w += p.GetStringWidth(r.text)
		} else {
			w += float64(p.shape(r, s.Size).Advance) / 64 * mm
		}
	}
	return w
}

// Write writes on the line at y, shrinking if it is wider than room. align is "L", "C" or "R" within the room.
func (p *Doc) Write(x, y, room float64, align, text string, s Style) {
	w := p.Width(text, s)
	if w > room {
		s.Size *= room / w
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
		shaped, scale := p.shape(r, s.Size), s.Size*mm/float64(r.face.Upem())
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

func (p *Doc) Wrap(text string, room float64, s Style) (lines []string) {
	line := ""
	for _, word := range strings.Fields(text) {
		if next := strings.TrimSpace(line + " " + word); line == "" || p.Width(next, s) <= room {
			line = next
		} else {
			lines, line = append(lines, line), word
		}
	}
	return append(lines, line)
}

func (p *Doc) Box(x, y, w, h float64, c RGB) {
	p.SetFillColor(c.r, c.g, c.b)
	p.Rect(x, y, w, h, "F")
}

// Dash draws a line to sign on.
func (p *Doc) Dash(x, y, room float64) {
	p.SetDrawColor(Soft.r, Soft.g, Soft.b)
	p.Line(x, y, x+room, y)
}

func (p *Doc) Rule(y float64, c RGB) {
	p.SetDrawColor(c.r, c.g, c.b)
	p.Line(Left, y, Right, y)
}

// Date shows 2026-02-16 as 16 Feb 2026.
func Date(iso string) string {
	d, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return d.Format("2 Jan 2006")
}

// ClassName shows "5 A" as "Class 5 A".
func ClassName(section string) string {
	if section != "" && section[0] >= '0' && section[0] <= '9' {
		return "Class " + section
	}
	return section
}

// New starts an A4 document in a school's colour. Add pages with AddPage.
func New(title, colours string, logo []byte) (*Doc, error) {
	fonts, err := loadFonts()
	if err != nil {
		return nil, err
	}
	p := &Doc{Fpdf: fpdf.New("P", "mm", "A4", ""), faces: map[rune]*font.Face{}, Colour: schoolColour(colours)}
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
	p.SetTitle(title, true)
	p.SetLineWidth(0.2)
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
		p.crest = min(40, 20*float64(plain.Bounds().Dx())/float64(plain.Bounds().Dy()))
	}
	return p, nil
}

func (p *Doc) Bytes() ([]byte, error) {
	var out bytes.Buffer
	err := p.Output(&out)
	return out.Bytes(), err
}

// Header draws the school's band, logo, name and address, starting at y. It is 37 mm high.
func (p *Doc) Header(y float64, school, address string) {
	p.Box(0, y, 210, 5, p.Colour)
	x := Left
	if p.crest > 0 {
		p.ImageOptions("logo", Left, y+13, p.crest, 0, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		x += p.crest + 5
	}
	p.Write(x, y+21, Right-x, "L", school, Style{17, true, p.Colour})
	p.Write(x, y+27, Right-x, "L", address, Style{9, false, Soft})
	p.Rule(y+37, p.Colour)
}

// File is a PDF as a response.
type File struct {
	ContentType  string `header:"Content-Type"`
	Disposition  string `header:"Content-Disposition"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

func (p *Doc) File(name string) (*File, error) {
	body, err := p.Bytes()
	return &File{"application/pdf", `inline; filename="` + name + `.pdf"`, "private, no-store", body}, err
}
