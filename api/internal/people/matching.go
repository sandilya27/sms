package people

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
)

// ImportField is something a file's column can be matched to.
type ImportField struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Required bool     `json:"required"`
	aliases  []string // other headings we recognise, simplified by heading()
}

var studentFields = []ImportField{
	{"admissionNo", "Admission no", true, []string{"admissionnumber", "admissionid", "admno", "admnno", "scholarno", "grno", "registrationno", "regno", "studentid"}},
	{"name", "Name", true, []string{"studentname", "studentsname", "nameofstudent", "nameofthestudent", "fullname", "studentfullname", "firstname", "studentfirstname"}},
	{"middleName", "Middle name", false, nil},
	{"lastName", "Last name", false, []string{"surname", "studentlastname"}},
	{"dateOfBirth", "Date of birth", true, []string{"dob", "birthdate", "studentdob", "dateofbirthddmmyyyy", "dobddmmyyyy"}},
	{"gender", "Gender", true, []string{"sex"}},
	{"admittedOn", "Admitted on", true, []string{"admissiondate", "dateofadmission", "admissiondt", "doa", "joiningdate", "dateofjoining"}},
	{"address", "Address", false, []string{"studentaddress", "residentialaddress", "presentaddress", "currentaddress", "permanentaddress"}},
	{"class", "Class", false, []string{"classname", "classsection", "std", "standard", "grade"}},
	{"section", "Section", false, []string{"sec", "sectionname", "division", "div"}},
	{"fatherName", "Father name", false, []string{"father", "fathersname", "fathersfullname", "nameoffather"}},
	{"fatherPhone", "Father phone", false, []string{"fathersphone", "fathermobile", "fathersmobile", "fathermobileno", "fathersmobileno", "fatherphoneno", "fathercontact", "fathercontactno", "fathermobilenumber"}},
	{"fatherEmail", "Father email", false, []string{"fathersemail", "fatheremailid"}},
	{"motherName", "Mother name", false, []string{"mother", "mothersname", "mothersfullname", "nameofmother"}},
	{"motherPhone", "Mother phone", false, []string{"mothersphone", "mothermobile", "mothersmobile", "mothermobileno", "mothersmobileno", "motherphoneno", "mothercontact", "mothercontactno", "mothermobilenumber"}},
	{"motherEmail", "Mother email", false, []string{"mothersemail", "motheremailid"}},
	{"guardianName", "Guardian name", false, []string{"guardian", "guardiansname", "parentname", "parentsname"}},
	{"guardianPhone", "Guardian or family phone", false, []string{"guardianphone", "guardianmobile", "guardianmobileno", "parentphone", "parentmobile", "parentmobileno", "mobile", "mobileno", "mobilenumber", "phone", "phoneno", "phonenumber", "contactno", "contactnumber", "smsmobileno"}},
	{"guardianEmail", "Guardian or family email", false, []string{"guardianemail", "parentemail", "parentemailid", "email", "emailid", "emailaddress"}},
	{"relation", "Guardian's relation", false, []string{"relation", "relationship", "guardianrelation"}},
}

var employeeFields = []ImportField{
	{"employeeNo", "Employee no", true, []string{"employeenumber", "employeeid", "employeecode", "empno", "empid", "empcode", "staffid", "staffno", "staffcode"}},
	{"name", "Name", true, []string{"employeename", "empname", "staffname", "teachername", "fullname", "firstname"}},
	{"middleName", "Middle name", false, nil},
	{"lastName", "Last name", false, []string{"surname"}},
	{"kind", "Kind", true, []string{"stafftype", "employeetype", "emptype", "staffcategory", "category", "type"}},
	{"jobTitle", "Job title", false, []string{"designation", "post", "position"}},
	{"phone", "Phone", false, []string{"mobile", "mobileno", "mobilenumber", "phoneno", "phonenumber", "contactno", "contactnumber"}},
	{"email", "Email", false, []string{"emailid", "emailaddress"}},
	{"joinedOn", "Joined on", true, []string{"joiningdate", "dateofjoining", "joindate", "doj"}},
}

// heading simplifies "Date of birth", "date_of_birth" and "DATE OF BIRTH:" to the same text.
func heading(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

const maxRows = 2000

type file struct {
	heads []string
	rows  []row
}
type row struct {
	line  int
	cells []string
}

func readCSV(raw string) (*file, error) {
	raw = strings.TrimPrefix(raw, "\uFEFF") // Excel adds this
	if strings.HasPrefix(raw, "PK\x03\x04") {
		return nil, huma.Error422UnprocessableEntity("This is an Excel file. In Excel, choose Save as, then “CSV UTF-8”.")
	}
	if !utf8.ValidString(raw) || strings.ContainsRune(raw, utf8.RuneError) {
		return nil, huma.Error422UnprocessableEntity("Some letters in this file can't be read. In Excel, save it as “CSV UTF-8”.")
	}
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	if first, _, _ := strings.Cut(raw, "\n"); !strings.Contains(first, ",") {
		for _, sep := range []rune{'\t', ';', '|'} { // other software doesn't always use commas
			if strings.ContainsRune(first, sep) {
				r.Comma = sep
				break
			}
		}
	}
	f := &file{}
	var err error
	if f.heads, err = r.Read(); err != nil {
		return nil, huma.Error422UnprocessableEntity("The file is empty or is not a CSV file.")
	}
	if len(f.heads) > 200 {
		return nil, huma.Error422UnprocessableEntity("The file has more than 200 columns.")
	}
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("The file is not a valid CSV file: " + err.Error() + ".")
		}
		line, _ := r.FieldPos(0)
		cells, blank := make([]string, len(f.heads)), true
		for i, v := range record {
			if v = strings.TrimSpace(v); v == "" {
				continue
			}
			if i >= len(f.heads) {
				return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("Line %d has more values than there are headings. A comma inside a value needs quotation marks around the value.", line))
			}
			cells[i], blank = v, false
		}
		if blank {
			continue // Excel often leaves blank lines at the end
		}
		if f.rows = append(f.rows, row{line, cells}); len(f.rows) > maxRows {
			return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("Import up to %d people at a time. Split the file and import each part.", maxRows))
		}
	}
	if len(f.rows) == 0 {
		return nil, huma.Error422UnprocessableEntity("The file has headings but no people.")
	}
	return f, nil
}

func savedMatches(ctx context.Context, q *sqlc.Queries, list string) (map[string]string, error) {
	rows, err := q.ListMatches(ctx, list)
	out := map[string]string{}
	for _, m := range rows {
		out[m.Source] = m.Target
	}
	return out, err
}

// guessColumns gives each column a field, or "" to leave it out. What the school chose last time comes first.
func guessColumns(heads []string, fields []ImportField, saved map[string]string) []string {
	out, used := make([]string, len(heads)), map[string]bool{"": true}
	take := func(i int, field string) {
		if out[i] == "" && !used[field] {
			out[i], used[field] = field, true
		}
	}
	for i, h := range heads {
		if t := saved[heading(h)]; slices.ContainsFunc(fields, func(f ImportField) bool { return f.Name == t }) {
			take(i, t)
		}
	}
	for i, h := range heads {
		key := heading(h)
		if _, chosen := saved[key]; chosen {
			continue
		}
		for _, f := range fields {
			if key != "" && (key == heading(f.Label) || key == heading(f.Name) || slices.Contains(f.aliases, key)) {
				take(i, f.Name)
			}
		}
	}
	return out
}

func checkColumns(heads, columns []string, fields []ImportField) error {
	if len(columns) != len(heads) {
		return huma.Error422UnprocessableEntity("The matched columns don't belong to this file. Choose the file again.")
	}
	seen := map[string]bool{}
	for _, c := range columns {
		i := slices.IndexFunc(fields, func(f ImportField) bool { return f.Name == c })
		if c != "" && i < 0 {
			return huma.Error422UnprocessableEntity("Unknown field: " + c + ".")
		}
		if c != "" && seen[c] {
			return huma.Error422UnprocessableEntity("Two columns are matched to " + fields[i].Label + ". Choose one.")
		}
		seen[c] = true
	}
	var missing []string
	for _, f := range fields {
		if f.Required && !seen[f.Name] {
			missing = append(missing, f.Label)
		}
	}
	if len(missing) > 0 {
		return huma.Error422UnprocessableEntity("The file also needs a column for: " + strings.Join(missing, ", ") + ".")
	}
	return nil
}

// person reads one row by field name.
func person(r row, columns []string) map[string]string {
	c := map[string]string{}
	for i, field := range columns {
		c[field] = r.cells[i]
	}
	c["name"] = strings.Join(strings.Fields(c["name"]+" "+c["middleName"]+" "+c["lastName"]), " ")
	return c
}

// classIn is the class as the file writes it, such as "V-A", or "V A" from two columns.
func classIn(c map[string]string) string { return strings.TrimSpace(c["class"] + " " + c["section"]) }

var (
	parts = regexp.MustCompile(`[0-9]+|\p{L}+`)
	roman = map[string]string{"i": "1", "ii": "2", "iii": "3", "iv": "4", "v": "5", "vi": "6", "vii": "7", "viii": "8", "ix": "9", "x": "10", "xi": "11", "xii": "12"}
	noise = []string{"class", "std", "standard", "grade", "section", "sec", "division", "div"}
)

// classKey simplifies "V-A", "Std 5 A", "5th A" and "Class 5 Section A" to the same text.
func classKey(s string) string {
	var out []string
	digits := false // whether the last part was a number
	for _, p := range parts.FindAllString(strings.ToLower(s), -1) {
		if slices.Contains(noise, p) || digits && slices.Contains([]string{"st", "nd", "rd", "th"}, p) {
			continue
		}
		if n, ok := roman[p]; ok && len(out) == 0 {
			p = n
		}
		number := p[0] >= '0' && p[0] <= '9'
		if number && digits {
			out = append(out, " ") // keeps class 1 section 1 apart from class 11
		}
		out, digits = append(out, p), number
	}
	return strings.Join(out, "")
}

// guessSections finds the section for each class in the file. Unclear ones are left out.
func guessSections(values []string, sections []sqlc.ListSectionsRow, saved map[string]string) map[string]uuid.UUID {
	byName, byKey, count := map[string]uuid.UUID{}, map[string]uuid.UUID{}, map[string]int{}
	for _, s := range sections {
		byName[sectionName(s)] = s.ID
		keys := []string{classKey(s.ClassName + " " + s.Name), classKey(s.ClassName)} // the class alone, if it has one section
		for _, k := range slices.Compact(keys) {
			byKey[k] = s.ID
			count[k]++
		}
	}
	out := map[string]uuid.UUID{}
	for _, v := range values {
		if target, chosen := saved[strings.ToLower(v)]; chosen {
			if id, ok := byName[target]; ok || target == "" {
				out[v] = id // uuid.Nil: leave these students unplaced
				continue
			}
		}
		if k := classKey(v); count[k] == 1 {
			out[v] = byKey[k]
		}
	}
	return out
}

// sectionName is how a section is remembered, so a match still works next year.
func sectionName(s sqlc.ListSectionsRow) string { return strings.ToLower(s.ClassName + "|" + s.Name) }

type PreviewColumn struct {
	Heading  string   `json:"heading"`
	Examples []string `json:"examples" nullable:"false"`
	Field    string   `json:"field" doc:"Our best guess. Empty means the column is left out"`
}
type PreviewClass struct {
	Value     string     `json:"value" doc:"As written in the file"`
	Students  int        `json:"students"`
	Matched   bool       `json:"matched"`
	SectionID *uuid.UUID `json:"sectionId,omitempty" doc:"Missing when the students are left unplaced"`
}
type SectionChoice struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type ImportPreview struct {
	People   int             `json:"people"`
	Fields   []ImportField   `json:"fields" nullable:"false"`
	Columns  []PreviewColumn `json:"columns" nullable:"false"`
	Classes  []PreviewClass  `json:"classes" nullable:"false"`
	Sections []SectionChoice `json:"sections" nullable:"false"`
}

// preview reads the file without saving anything. columns is nil the first time.
func preview(ctx context.Context, q *sqlc.Queries, f *file, fields []ImportField, list string, columns []string) (*ImportPreview, error) {
	if columns == nil {
		saved, err := savedMatches(ctx, q, list)
		if err != nil {
			return nil, err
		}
		columns = guessColumns(f.heads, fields, saved)
	} else if err := checkColumns(f.heads, columns, fields); err != nil {
		return nil, err
	}
	out := &ImportPreview{People: len(f.rows), Fields: fields, Columns: []PreviewColumn{}, Classes: []PreviewClass{}, Sections: []SectionChoice{}}
	for i, h := range f.heads {
		c := PreviewColumn{Heading: strings.TrimSpace(h), Examples: []string{}, Field: columns[i]}
		for _, r := range f.rows {
			if v := r.cells[i]; v != "" && !slices.Contains(c.Examples, v) {
				if c.Examples = append(c.Examples, v); len(c.Examples) == 3 {
					break
				}
			}
		}
		if c.Heading == "" && len(c.Examples) == 0 {
			c.Heading = "(empty column)"
		}
		out.Columns = append(out.Columns, c)
	}
	return out, nil
}

func (p *ImportPreview) addClasses(ctx context.Context, q *sqlc.Queries, f *file, columns []string, year uuid.UUID) error {
	count, values := map[string]int{}, []string{}
	for _, r := range f.rows {
		if v := classIn(person(r, columns)); v != "" {
			if count[v]++; count[v] == 1 {
				values = append(values, v)
			}
		}
	}
	slices.Sort(values)
	sections, err := q.ListSections(ctx, sqlc.ListSectionsParams{YearID: &year, Scope: int32(access.School)})
	if err != nil {
		return err
	}
	for _, s := range sections {
		p.Sections = append(p.Sections, SectionChoice{s.ID, s.ClassName + " " + s.Name})
	}
	saved, err := savedMatches(ctx, q, "classes")
	if err != nil {
		return err
	}
	guesses := guessSections(values, sections, saved)
	for _, v := range values {
		id, ok := guesses[v]
		c := PreviewClass{Value: v, Students: count[v], Matched: ok}
		if id != uuid.Nil {
			c.SectionID = &id
		}
		p.Classes = append(p.Classes, c)
	}
	return nil
}
