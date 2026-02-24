package people

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type RowError struct {
	Line    int    `json:"line" doc:"Line in the file, where the headings are line 1"`
	Message string `json:"message"`
}

// ImportResult has either errors or people added, never both.
type ImportResult struct {
	Added  int        `json:"added"`
	Errors []RowError `json:"errors" nullable:"false"`
}

// ImportFile is the file, and which field each of its columns holds, in order.
type ImportFile struct {
	CSV     string   `json:"csv" maxLength:"900000"`
	Columns []string `json:"columns,omitempty" maxItems:"200" doc:"One field name per column, or an empty string to leave it out. Guessed when missing"`
}

type ClassMatch struct {
	Value     string     `json:"value" maxLength:"200"`
	SectionID *uuid.UUID `json:"sectionId,omitempty" doc:"Leave out to add these students without a class"`
}

// load reads the file and settles its columns.
func (in ImportFile) load(ctx context.Context, q *sqlc.Queries, fields []ImportField, list string) (*file, []string, error) {
	f, err := readCSV(in.CSV)
	if err != nil {
		return nil, nil, err
	}
	columns := in.Columns
	if columns == nil {
		saved, err := savedMatches(ctx, q, list)
		if err != nil {
			return nil, nil, err
		}
		columns = guessColumns(f.heads, fields, saved)
	}
	return f, columns, checkColumns(f.heads, columns, fields)
}

func saveColumns(ctx context.Context, q *sqlc.Queries, school uuid.UUID, list string, heads, columns []string) error {
	for i, h := range heads {
		if key := heading(h); key != "" {
			if err := q.SaveMatch(ctx, sqlc.SaveMatchParams{SchoolID: school, List: list, Source: key, Target: columns[i]}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p problems) report(line int, fields []ImportField) (out []RowError) {
	for field, message := range p {
		label := fields[slices.IndexFunc(fields, func(f ImportField) bool { return f.Name == field })].Label
		out = append(out, RowError{line, label + " " + message + "."})
	}
	return out
}

func (p problems) reportGuardian(line int, who string) (out []RowError) {
	for field, message := range p {
		out = append(out, RowError{line, who + " " + field + " " + message + "."})
	}
	return out
}

// repeated finds numbers used twice in the file or already in the school.
func repeated(rows []row, numbers []string, label string, taken func([]string) ([]string, error)) (out []RowError, err error) {
	first, all := map[string]int{}, []string{}
	for i, r := range rows {
		n := strings.ToLower(strings.Join(strings.Fields(numbers[i]), " "))
		if n == "" {
			continue
		}
		if line, seen := first[n]; seen {
			out = append(out, RowError{r.line, fmt.Sprintf("%s %s is also on line %d.", label, numbers[i], line)})
		} else {
			first[n] = r.line
			all = append(all, n)
		}
	}
	used, err := taken(all)
	for _, n := range used {
		out = append(out, RowError{first[n], fmt.Sprintf("%s %s is already used in your school.", label, n)})
	}
	return out, err
}

func rejected(errs []RowError) *httpapi.One[ImportResult] {
	slices.SortFunc(errs, func(a, b RowError) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return strings.Compare(a.Message, b.Message)
	})
	return &httpapi.One[ImportResult]{Body: ImportResult{Errors: errs}}
}

// guardiansIn finds up to three people in a row. A phone or email with no guardian's name
// belongs to the family, so it fills in for parents who have none of their own.
func guardiansIn(c map[string]string, line int) (out []GuardianInput, errs []RowError) {
	add := func(who string, g GuardianInput) {
		p := g.check()
		if g.Phone == "" { // old records often lack one
			delete(p, "phone")
		}
		errs = append(errs, p.reportGuardian(line, who)...)
		out = append(out, g)
	}
	father := GuardianInput{c["fatherName"], c["fatherPhone"], c["fatherEmail"], "father"}
	mother := GuardianInput{c["motherName"], c["motherPhone"], c["motherEmail"], "mother"}
	other := GuardianInput{c["guardianName"], c["guardianPhone"], c["guardianEmail"], c["relation"]}
	if other.Name == "" && father.Name+mother.Name != "" {
		first := &father
		if father.Name == "" {
			first = &mother
		}
		if first.Email == "" {
			first.Email = other.Email
		}
		for _, g := range []*GuardianInput{&father, &mother} {
			if g.Name != "" && g.Phone == "" {
				g.Phone = other.Phone
			}
		}
		other = GuardianInput{}
	}
	if father.Name+father.Phone+father.Email != "" {
		add("Father", father)
	}
	if mother.Name+mother.Phone+mother.Email != "" {
		add("Mother", mother)
	}
	if other.Name+other.Phone+other.Email != "" {
		add("Guardian", other)
	}
	return out, errs
}

type newStudent struct {
	StudentInput
	guardians []GuardianInput
	section   uuid.UUID // uuid.Nil: no class yet
}

func importRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/students/import/preview", Permission: "students:manage", Summary: "Read a students file and suggest how its columns and classes match. Saves nothing"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				ImportFile
				YearID uuid.UUID `json:"yearId"`
			}
		}) (*httpapi.One[ImportPreview], error) {
			f, err := readCSV(in.Body.CSV)
			if err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			p, err := preview(ctx, q, f, studentFields, "student_columns", in.Body.Columns)
			if err != nil {
				return nil, err
			}
			if in.Body.Columns != nil {
				err = p.addClasses(ctx, q, f, in.Body.Columns, in.Body.YearID)
			}
			return &httpapi.One[ImportPreview]{Body: *p}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/employees/import/preview", Permission: "employees:manage", Summary: "Read a staff file and suggest how its columns match. Saves nothing"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[ImportFile]) (*httpapi.One[ImportPreview], error) {
			f, err := readCSV(in.Body.CSV)
			if err != nil {
				return nil, err
			}
			p, err := preview(ctx, sqlc.New(req.Tx), f, employeeFields, "employee_columns", in.Body.Columns)
			if err != nil {
				return nil, err
			}
			return &httpapi.One[ImportPreview]{Body: *p}, nil
		})

	// shortcut: rows are saved one at a time inside the request; move to a worker job if 2,000 rows is not enough.
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/students/import", Permission: "students:manage", Summary: "Add students from a CSV file. One mistake stops the whole file"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				ImportFile
				YearID  uuid.UUID    `json:"yearId" doc:"The year the classes belong to"`
				Classes []ClassMatch `json:"classes,omitempty" maxItems:"500" doc:"Which section each class in the file means. The rest are guessed"`
			}
		}) (*httpapi.One[ImportResult], error) {
			q := sqlc.New(req.Tx)
			f, columns, err := in.Body.load(ctx, q, studentFields, "student_columns")
			if err != nil {
				return nil, err
			}
			sections, err := q.ListSections(ctx, sqlc.ListSectionsParams{YearID: &in.Body.YearID, Scope: int32(access.School)})
			if err != nil {
				return nil, err
			}

			// Remember the matches even if a row is wrong, so the corrected file needs no matching.
			if err := saveColumns(ctx, q, req.School, "student_columns", f.heads, columns); err != nil {
				return nil, err
			}
			for _, m := range in.Body.Classes {
				target := ""
				if m.SectionID != nil {
					i := slices.IndexFunc(sections, func(s sqlc.ListSectionsRow) bool { return s.ID == *m.SectionID })
					if i < 0 {
						return nil, httpapi.Invalid(map[string]string{"classes": "a chosen section is not in this year"})
					}
					target = sectionName(sections[i])
				}
				if err := q.SaveMatch(ctx, sqlc.SaveMatchParams{SchoolID: req.School, List: "classes", Source: strings.ToLower(m.Value), Target: target}); err != nil {
					return nil, err
				}
			}

			people, values, numbers := []map[string]string{}, []string{}, []string{}
			for _, r := range f.rows {
				c := person(r, columns)
				people, values, numbers = append(people, c), append(values, classIn(c)), append(numbers, c["admissionNo"])
			}
			saved, err := savedMatches(ctx, q, "classes")
			if err != nil {
				return nil, err
			}
			placed := guessSections(values, sections, saved)
			errs, err := repeated(f.rows, numbers, "Admission no", func(n []string) ([]string, error) { return q.TakenAdmissionNumbers(ctx, n) })
			if err != nil {
				return nil, err
			}

			students, wanted := []newStudent{}, map[uuid.UUID][]int{} // wanted: lines asking for each section
			for i, c := range people {
				line := f.rows[i].line
				s := newStudent{StudentInput: StudentInput{AdmissionNo: c["admissionNo"], Name: c["name"], DateOfBirth: c["dateOfBirth"],
					Gender: c["gender"], Address: c["address"], AdmittedOn: c["admittedOn"]}}
				errs = append(errs, s.check().report(line, studentFields)...)
				var wrong []RowError
				s.guardians, wrong = guardiansIn(c, line)
				errs = append(errs, wrong...)
				if v := values[i]; v != "" {
					id, ok := placed[v]
					if !ok {
						errs = append(errs, RowError{line, fmt.Sprintf("Class “%s” doesn't match a section in this year.", v)})
					} else if s.section = id; id != uuid.Nil {
						wanted[id] = append(wanted[id], line)
					}
				}
				students = append(students, s)
			}

			ids := make([]uuid.UUID, 0, len(wanted))
			for id := range wanted {
				ids = append(ids, id)
			}
			slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) }) // same order every time, so imports can't deadlock
			for _, id := range ids {
				section, err := q.LockSection(ctx, id)
				if err != nil {
					return nil, err
				}
				used, err := q.CountSeats(ctx, id)
				if err != nil {
					return nil, err
				}
				free := max(int(section.Capacity)-int(used), 0)
				if lines := wanted[id]; len(lines) > free {
					errs = append(errs, RowError{lines[free], fmt.Sprintf("This section has only %d free seats, and the file has %d students for it.", free, len(lines))})
				}
			}
			if len(errs) > 0 {
				return rejected(errs), nil
			}

			for _, s := range students {
				id, err := q.CreateStudent(ctx, studentParams(req.School, s.StudentInput))
				if err != nil {
					return nil, err
				}
				for _, g := range s.guardians {
					if err := saveGuardian(ctx, q, req.School, id, g); err != nil {
						return nil, err
					}
				}
				if s.section != uuid.Nil {
					if err := q.Enroll(ctx, sqlc.EnrollParams{SchoolID: req.School, StudentID: id, YearID: in.Body.YearID, SectionID: s.section}); err != nil {
						return nil, err
					}
				}
			}
			return &httpapi.One[ImportResult]{Body: ImportResult{Added: len(students), Errors: []RowError{}}}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/employees/import", Permission: "employees:manage", Summary: "Add teachers and staff from a CSV file. One mistake stops the whole file"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[ImportFile]) (*httpapi.One[ImportResult], error) {
			q := sqlc.New(req.Tx)
			f, columns, err := in.Body.load(ctx, q, employeeFields, "employee_columns")
			if err != nil {
				return nil, err
			}
			if err := saveColumns(ctx, q, req.School, "employee_columns", f.heads, columns); err != nil {
				return nil, err
			}
			people, numbers, errs := []EmployeeInput{}, []string{}, []RowError{}
			for _, r := range f.rows {
				c := person(r, columns)
				e := EmployeeInput{EmployeeNo: c["employeeNo"], Name: c["name"], Kind: c["kind"], JobTitle: c["jobTitle"], Phone: c["phone"], Email: c["email"], JoinedOn: c["joinedOn"]}
				numbers = append(numbers, c["employeeNo"])
				errs = append(errs, e.check().report(r.line, employeeFields)...)
				people = append(people, e)
			}
			used, err := repeated(f.rows, numbers, "Employee no", func(n []string) ([]string, error) { return q.TakenEmployeeNumbers(ctx, n) })
			if err != nil {
				return nil, err
			}
			if errs = append(errs, used...); len(errs) > 0 {
				return rejected(errs), nil
			}
			for _, e := range people {
				if _, err := q.CreateEmployee(ctx, employeeParams(req.School, e)); err != nil {
					return nil, err
				}
			}
			return &httpapi.One[ImportResult]{Body: ImportResult{Added: len(people), Errors: []RowError{}}}, nil
		})
}
