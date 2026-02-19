package people

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

const maxRows = 2000

type RowError struct {
	Line    int    `json:"line" doc:"Line in the file, where the headings are line 1"`
	Message string `json:"message"`
}

// ImportResult has either errors or people added, never both.
type ImportResult struct {
	Added  int        `json:"added"`
	Errors []RowError `json:"errors" nullable:"false"`
}

type row struct {
	line  int
	cells map[string]string
}

// heading treats "Date of birth", "date_of_birth" and "DateOfBirth" as the same.
func heading(s string) string {
	return strings.NewReplacer(" ", "", "_", "", "-", "", ".", "").Replace(strings.ToLower(strings.TrimSpace(s)))
}

func readCSV(raw string, required []string) ([]row, error) {
	raw = strings.TrimPrefix(raw, "\uFEFF") // Excel adds this
	if !utf8.ValidString(raw) || strings.ContainsRune(raw, utf8.RuneError) {
		return nil, huma.Error422UnprocessableEntity("Some letters in this file can't be read. In Excel, save it as “CSV UTF-8”.")
	}
	r := csv.NewReader(bytes.NewReader([]byte(raw)))
	r.FieldsPerRecord = -1
	heads, err := r.Read()
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("The file is empty or is not a CSV file.")
	}
	for i := range heads {
		heads[i] = heading(heads[i])
	}
	var missing []string
	for _, name := range required {
		if !slices.Contains(heads, heading(name)) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, huma.Error422UnprocessableEntity("The first line must have these headings too: " + strings.Join(missing, ", ") + ".")
	}

	var rows []row
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("The file is not a valid CSV file: " + err.Error() + ".")
		}
		line, _ := r.FieldPos(0)
		cells := map[string]string{}
		for i, v := range record {
			if v = strings.TrimSpace(v); v != "" && i < len(heads) {
				cells[heads[i]] = v
			}
		}
		if len(cells) == 0 {
			continue // Excel often leaves blank lines at the end
		}
		if rows = append(rows, row{line, cells}); len(rows) > maxRows {
			return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("Import up to %d people at a time. Split the file and import each part.", maxRows))
		}
	}
	if len(rows) == 0 {
		return nil, huma.Error422UnprocessableEntity("The file has headings but no people.")
	}
	return rows, nil
}

// labels turns API field names into the headings people see in the file.
var labels = map[string]string{
	"admissionNo": "Admission no", "name": "Name", "dateOfBirth": "Date of birth", "gender": "Gender", "address": "Address",
	"admittedOn": "Admitted on", "employeeNo": "Employee no", "kind": "Kind", "jobTitle": "Job title", "phone": "Phone", "email": "Email",
	"joinedOn": "Joined on",
}

func (p problems) report(line int, prefix string) (out []RowError) {
	for field, message := range p {
		label := labels[field]
		if prefix != "" {
			label = prefix + " " + strings.ToLower(field)
		}
		out = append(out, RowError{line, label + " " + message + "."})
	}
	return out
}

// repeated finds numbers used twice in the file or already in the school.
func repeated(rows []row, column, label string, taken func([]string) ([]string, error)) (out []RowError, err error) {
	first := map[string]int{}
	for _, r := range rows {
		n := strings.ToLower(strings.Join(strings.Fields(r.cells[column]), " "))
		if n == "" {
			continue
		}
		if line, seen := first[n]; seen {
			out = append(out, RowError{r.line, fmt.Sprintf("%s %s is also on line %d.", label, r.cells[column], line)})
		} else {
			first[n] = r.line
		}
	}
	numbers := make([]string, 0, len(first))
	for n := range first {
		numbers = append(numbers, n)
	}
	used, err := taken(numbers)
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

type newStudent struct {
	StudentInput
	guardian *GuardianInput
	section  *uuid.UUID
}

func importRoutes(r httpapi.Router) {
	// shortcut: rows are saved one at a time inside the request; move to a worker job if 2,000 rows is not enough.
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/students/import", Permission: "students:manage", Summary: "Add students from a CSV file. One mistake stops the whole file"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				YearID uuid.UUID `json:"yearId" doc:"The year the class and section columns refer to"`
				CSV    string    `json:"csv" maxLength:"900000"`
			}
		}) (*httpapi.One[ImportResult], error) {
			rows, err := readCSV(in.Body.CSV, []string{"Admission no", "Name", "Date of birth", "Gender", "Admitted on"})
			if err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			errs, err := repeated(rows, "admissionno", "Admission no", func(n []string) ([]string, error) { return q.TakenAdmissionNumbers(ctx, n) })
			if err != nil {
				return nil, err
			}
			sections, err := q.ListSections(ctx, sqlc.ListSectionsParams{YearID: &in.Body.YearID, Scope: int32(access.School)})
			if err != nil {
				return nil, err
			}
			byName := map[string]uuid.UUID{}
			for _, s := range sections {
				byName[strings.ToLower(s.ClassName+"|"+s.Name)] = s.ID
			}

			students, wanted := []newStudent{}, map[uuid.UUID][]int{} // wanted: lines asking for each section
			for _, r := range rows {
				c := r.cells
				s := newStudent{StudentInput: StudentInput{AdmissionNo: c["admissionno"], Name: c["name"], DateOfBirth: c["dateofbirth"],
					Gender: c["gender"], Address: c["address"], AdmittedOn: c["admittedon"]}}
				errs = append(errs, s.check().report(r.line, "")...)
				if c["guardianname"]+c["guardianphone"]+c["guardianemail"] != "" {
					s.guardian = &GuardianInput{c["guardianname"], c["guardianphone"], c["guardianemail"], c["relation"]}
					errs = append(errs, s.guardian.check().report(r.line, "Guardian")...)
				}
				if c["class"]+c["section"] != "" {
					if id, ok := byName[strings.ToLower(c["class"]+"|"+c["section"])]; ok {
						s.section = &id
						wanted[id] = append(wanted[id], r.line)
					} else {
						errs = append(errs, RowError{r.line, strings.TrimSpace(fmt.Sprintf("Class %s section %s", c["class"], c["section"])) + " doesn't exist in this year."})
					}
				}
				students = append(students, s)
			}

			ids := make([]uuid.UUID, 0, len(wanted))
			for id := range wanted {
				ids = append(ids, id)
			}
			slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) }) // same order every time, so imports can't deadlock
			years := map[uuid.UUID]uuid.UUID{}
			for _, id := range ids {
				section, err := q.LockSection(ctx, id)
				if err != nil {
					return nil, err
				}
				used, err := q.CountSeats(ctx, id)
				if err != nil {
					return nil, err
				}
				years[id] = section.YearID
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
				if s.guardian != nil {
					if err := saveGuardian(ctx, q, req.School, id, *s.guardian); err != nil {
						return nil, err
					}
				}
				if s.section != nil {
					if err := q.Enroll(ctx, sqlc.EnrollParams{SchoolID: req.School, StudentID: id, YearID: years[*s.section], SectionID: *s.section}); err != nil {
						return nil, err
					}
				}
			}
			return &httpapi.One[ImportResult]{Body: ImportResult{Added: len(students), Errors: []RowError{}}}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/employees/import", Permission: "employees:manage", Summary: "Add teachers and staff from a CSV file. One mistake stops the whole file"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				CSV string `json:"csv" maxLength:"900000"`
			}
		}) (*httpapi.One[ImportResult], error) {
			rows, err := readCSV(in.Body.CSV, []string{"Employee no", "Name", "Kind", "Joined on"})
			if err != nil {
				return nil, err
			}
			q := sqlc.New(req.Tx)
			errs, err := repeated(rows, "employeeno", "Employee no", func(n []string) ([]string, error) { return q.TakenEmployeeNumbers(ctx, n) })
			if err != nil {
				return nil, err
			}
			people := []EmployeeInput{}
			for _, r := range rows {
				c := r.cells
				e := EmployeeInput{EmployeeNo: c["employeeno"], Name: c["name"], Kind: c["kind"], JobTitle: c["jobtitle"], Phone: c["phone"], Email: c["email"], JoinedOn: c["joinedon"]}
				errs = append(errs, e.check().report(r.line, "")...)
				people = append(people, e)
			}
			if len(errs) > 0 {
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
