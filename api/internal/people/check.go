package people

import (
	"regexp"
	"strings"
	"time"
)

// The same checks run on forms and on imported files.

var (
	phonePattern = regexp.MustCompile(`^[6-9][0-9]{9}$`)
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	India        = time.FixedZone("IST", 5*3600+1800)
)

// Phone turns the ways people write an Indian mobile number into +91 and ten digits.
func Phone(raw string) (string, bool) {
	digits := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(raw)
	if len(digits) > 10 {
		for _, prefix := range []string{"+91", "0091", "91", "0"} {
			if rest, ok := strings.CutPrefix(digits, prefix); ok {
				digits = rest
				break
			}
		}
	}
	return "+91" + digits, phonePattern.MatchString(digits)
}

// date accepts 2026-04-01, the Indian order 1/4/2026, and what Excel and databases make of them.
// Two-digit years come last, so 1/4/2026 is never read as the year 20.
func date(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	for _, layout := range []string{"2006-01-02", "2/1/2006", "2-1-2006", "2.1.2006", "2-Jan-2006", "2 Jan 2006", "2 January 2006",
		"2006-01-02 15:04:05", "2006-01-02T15:04:05", "2/1/2006 15:04", "2-1-2006 15:04", "2/1/06", "2-1-06", "2-Jan-06"} {
		if t, err := time.Parse(layout, raw); err == nil && t.Year() >= 1900 {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

// Today is the date in India, as 2026-02-16.
func Today() string { return time.Now().In(India).Format("2006-01-02") }

type problems map[string]string

func (p problems) text(field string, v *string, limit int, required bool) {
	*v = strings.Join(strings.Fields(*v), " ")
	if required && *v == "" {
		p[field] = "is required"
	} else if len([]rune(*v)) > limit {
		p[field] = "is too long"
	}
}

func (p problems) date(field string, v *string, required bool) {
	if *v = strings.TrimSpace(*v); *v == "" && !required {
		return
	}
	d, ok := date(*v)
	if !ok {
		p[field] = "must be a date, such as 25/06/2015"
	} else if d > Today() {
		p[field] = "can't be in the future"
	}
	*v = d
}

func (p problems) phone(field string, v *string, required bool) {
	if *v = strings.TrimSpace(*v); *v == "" {
		if required {
			p[field] = "is required"
		}
		return
	}
	n, ok := Phone(*v)
	if !ok {
		p[field] = "must be a 10-digit Indian mobile number"
	}
	*v = n
}

func (p problems) email(field string, v *string) {
	*v = strings.ToLower(strings.TrimSpace(*v))
	if *v != "" && (len(*v) > 254 || !emailPattern.MatchString(*v)) {
		p[field] = "is not a valid email address"
	}
}

func (p problems) choice(field string, v *string, names map[string]string, message string) {
	got, ok := names[strings.ToLower(strings.TrimSpace(*v))]
	if !ok {
		p[field] = message
	}
	*v = got
}

type StudentInput struct {
	AdmissionNo string `json:"admissionNo"`
	Name        string `json:"name"`
	DateOfBirth string `json:"dateOfBirth"`
	Gender      string `json:"gender"`
	Address     string `json:"address"`
	AdmittedOn  string `json:"admittedOn"`
	LeftOn      string `json:"leftOn" doc:"Empty while the student is at the school"`
}

func (s *StudentInput) check() problems {
	p := problems{}
	p.text("admissionNo", &s.AdmissionNo, 40, true)
	p.text("name", &s.Name, 120, true)
	p.text("address", &s.Address, 300, false)
	p.date("dateOfBirth", &s.DateOfBirth, true)
	p.date("admittedOn", &s.AdmittedOn, true)
	p.date("leftOn", &s.LeftOn, false)
	p.choice("gender", &s.Gender, map[string]string{"f": "female", "female": "female", "girl": "female", "m": "male", "male": "male", "boy": "male", "o": "other", "other": "other"},
		"must be female, male or other")
	if len(p) == 0 && s.AdmittedOn <= s.DateOfBirth { // ISO dates sort as text
		p["admittedOn"] = "must be after the date of birth"
	}
	if len(p) == 0 && s.LeftOn != "" && s.LeftOn < s.AdmittedOn {
		p["leftOn"] = "can't be before the admission date"
	}
	return p
}

type GuardianInput struct {
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Relation string `json:"relation"`
}

func (g *GuardianInput) check() problems {
	p := problems{}
	p.text("name", &g.Name, 120, true)
	p.phone("phone", &g.Phone, true)
	p.email("email", &g.Email)
	p.choice("relation", &g.Relation, map[string]string{"mother": "mother", "father": "father", "guardian": "guardian", "": "guardian"},
		"must be mother, father or guardian")
	return p
}

type EmployeeInput struct {
	EmployeeNo string `json:"employeeNo"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	JobTitle   string `json:"jobTitle"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	JoinedOn   string `json:"joinedOn"`
	LeftOn     string `json:"leftOn" doc:"Empty while the person works at the school"`
}

func (e *EmployeeInput) check() problems {
	p := problems{}
	p.text("employeeNo", &e.EmployeeNo, 40, true)
	p.text("name", &e.Name, 120, true)
	p.text("jobTitle", &e.JobTitle, 80, false)
	p.phone("phone", &e.Phone, false)
	p.email("email", &e.Email)
	p.date("joinedOn", &e.JoinedOn, true)
	p.date("leftOn", &e.LeftOn, false)
	p.choice("kind", &e.Kind, map[string]string{"teacher": "teacher", "teaching": "teacher", "teaching staff": "teacher",
		"staff": "staff", "other staff": "staff", "non-teaching": "staff", "non teaching": "staff", "nonteaching": "staff", "non-teaching staff": "staff", "non teaching staff": "staff"}, "must be teacher or staff")
	if len(p) == 0 && e.LeftOn != "" && e.LeftOn < e.JoinedOn {
		p["leftOn"] = "can't be before the joining date"
	}
	return p
}

// Applicant is a child someone wants to admit, and who to contact about it.
type Applicant struct {
	Name           string `json:"name"`
	DateOfBirth    string `json:"dateOfBirth"`
	Gender         string `json:"gender"`
	Address        string `json:"address"`
	PreviousSchool string `json:"previousSchool"`
	Guardian       string `json:"guardian"`
	Relation       string `json:"relation"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
}

// Check tidies the details and names each wrong one.
func (a *Applicant) Check() map[string]string {
	p := problems{}
	p.text("name", &a.Name, 120, true)
	p.date("dateOfBirth", &a.DateOfBirth, true)
	p.choice("gender", &a.Gender, map[string]string{"female": "female", "male": "male", "other": "other"}, "must be female, male or other")
	p.text("address", &a.Address, 300, false)
	p.text("previousSchool", &a.PreviousSchool, 120, false)
	p.text("guardian", &a.Guardian, 120, true)
	p.choice("relation", &a.Relation, map[string]string{"mother": "mother", "father": "father", "guardian": "guardian"}, "must be mother, father or guardian")
	p.phone("phone", &a.Phone, true)
	p.email("email", &a.Email)
	return p
}
