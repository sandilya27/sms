// Package access answers who is signed in and what they may do.
package access

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
)

// Scope is how much of a school a permission covers. Larger includes smaller.
type Scope int

const (
	None   Scope = iota
	Own          // own records, or linked children for parents
	Class        // assigned sections and subjects
	School       // the whole school
)

const (
	SchoolAdmin   = "school_admin"
	Principal     = "principal"
	VicePrincipal = "vice_principal"
	Teacher       = "teacher"
	Accountant    = "accountant"
	Student       = "student"
	Parent        = "parent"
	Staff         = "staff"
)

type grants map[string]Scope

// Each module adds its permissions here. The plan is in docs/ARCHITECTURE.md, section 6.
var schoolPermissions = map[string]grants{
	"academic_years:read": {
		SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: School,
		Accountant: School, Student: School, Parent: School, Staff: School,
	},
	"academic_years:create": {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"audit_logs:read":       {SchoolAdmin: School, Principal: School},

	"school:read":   {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"school:manage": {SchoolAdmin: School},
	"roles:read":    {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"roles:manage":  {SchoolAdmin: School},

	"classes:read":     {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School, Teacher: Class},
	"classes:manage":   {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"students:read":    {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School, Teacher: Class, Student: Own, Parent: Own},
	"students:manage":  {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"employees:read":   {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School, Teacher: Own, Staff: Own},
	"employees:manage": {SchoolAdmin: School, Principal: School},

	"timetable:read":          {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: School, Student: Own, Parent: Own},
	"timetable:manage":        {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"attendance:read":         {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class, Student: Own, Parent: Own},
	"attendance:manage":       {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class},
	"attendance:report":       {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"staff_attendance:read":   {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School, Teacher: Own, Staff: Own},
	"staff_attendance:manage": {SchoolAdmin: School, Principal: School, VicePrincipal: School},

	"leave:read":    {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class, Accountant: Own, Student: Own, Parent: Own, Staff: Own},
	"leave:request": {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class, Accountant: Own, Student: Own, Parent: Own, Staff: Own},
	"leave:decide":  {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class},

	"exams:read":   {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class},
	"exams:manage": {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"exams:report": {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"marks:manage": {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class},
	"results:read": {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Class, Student: Own, Parent: Own},

	"fees:read":    {SchoolAdmin: School, Principal: School, Accountant: School, Student: Own, Parent: Own},
	"fees:report":  {SchoolAdmin: School, Principal: School, Accountant: School},
	"fees:manage":  {SchoolAdmin: School, Accountant: School},
	"fees:approve": {SchoolAdmin: School},
	"fees:pay":     {Parent: Own},

	"admissions:read":   {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School},
	"admissions:manage": {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"admissions:decide": {SchoolAdmin: School, Principal: School},

	"payroll:report":  {SchoolAdmin: School, Principal: School, Accountant: School},
	"payroll:manage":  {SchoolAdmin: School, Accountant: School},
	"payroll:approve": {SchoolAdmin: School},
	"payslips:read":   {SchoolAdmin: School, Principal: School, Accountant: School, VicePrincipal: Own, Teacher: Own, Staff: Own},

	// Someone with the duty of the same name gets all of these for the whole school. See Scope.
	"library:read":     {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School, Teacher: Own, Student: Own, Parent: Own, Staff: Own},
	"library:manage":   {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"transport:read":   {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School, Student: Own, Parent: Own},
	"transport:report": {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School},
	"transport:manage": {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"hostel:read":      {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School, Student: Own, Parent: Own},
	"hostel:report":    {SchoolAdmin: School, Principal: School, VicePrincipal: School, Accountant: School},
	"hostel:manage":    {SchoolAdmin: School, Principal: School, VicePrincipal: School},

	"announcements:read":   {SchoolAdmin: School, Principal: School, VicePrincipal: School, Teacher: Own, Accountant: Own, Student: Own, Parent: Own, Staff: Own},
	"announcements:manage": {SchoolAdmin: School, Principal: School, VicePrincipal: School},
	"notifications:read":   {SchoolAdmin: Own, Principal: Own, VicePrincipal: Own, Teacher: Own, Accountant: Own, Student: Own, Parent: Own, Staff: Own},
}

// Held by every Super Admin and nobody else.
var platformPermissions = []string{"platform_schools:read", "platform_schools:manage"}

func IsSchoolPermission(p string) bool   { _, ok := schoolPermissions[p]; return ok }
func IsPlatformPermission(p string) bool { return slices.Contains(platformPermissions, p) }

// Look is how a school's pages appear.
type Look struct {
	Colours string `json:"colours" pattern:"^(bottle|maroon|navy|royal|plum|teal|rust|slate|#[0-9a-f]{6})$" patternDescription:"one of our colours, or #rrggbb"`
	Menu    string `json:"menu" enum:"light,colour,dark"`
	Corners string `json:"corners" enum:"square,soft,round"`
	Motto   string `json:"motto" maxLength:"80"`
	Logo    string `json:"logo" readOnly:"true" doc:"Address part for GET /logos/{hash}. Empty when there is none"`
}

type Membership struct {
	SchoolID uuid.UUID
	Name     string
	Look     Look
	Roles    []string
	Duties   []string // library, transport or hostel, for a librarian and others like them
}

type Person struct {
	UserID     uuid.UUID
	Name       string
	Email      string
	SuperAdmin bool
	Schools    []Membership
	Active     *Membership // the school being worked in
	// Set until a student replaces the password the school gave them. Nothing else works before that.
	MustChangePassword bool
}

// Scope is the widest scope any of the person's roles or duties gives in the active school.
func (p *Person) Scope(permission string) Scope {
	widest := None
	if p.Active != nil {
		if area, _, _ := strings.Cut(permission, ":"); slices.Contains(p.Active.Duties, area) {
			return School
		}
		for _, role := range p.Active.Roles {
			widest = max(widest, schoolPermissions[permission][role])
		}
	}
	return widest
}

// Permissions lists everything the person can do now, for building menus.
func (p *Person) Permissions() []string {
	out := []string{}
	for name := range schoolPermissions {
		if p.Scope(name) > None {
			out = append(out, name)
		}
	}
	if p.SuperAdmin {
		out = append(out, platformPermissions...)
	}
	slices.Sort(out)
	return out
}

var ErrSignedOut = errors.New("not signed in")

func HashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// Load finds the person behind a session token and records them as the actor.
// Suspended people and schools drop out here, on their next request.
func Load(ctx context.Context, tx pgx.Tx, token string, a db.Actor) (*Person, error) {
	if token == "" {
		return nil, ErrSignedOut
	}
	q := sqlc.New(tx)
	s, err := q.GetSession(ctx, HashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSignedOut
	}
	if err != nil {
		return nil, err
	}
	a.UserID = s.UserID
	if err := db.SetActor(ctx, tx, a); err != nil {
		return nil, err
	}
	p := &Person{UserID: s.UserID, Name: s.Name, Email: s.Email, SuperAdmin: s.IsSuperAdmin, MustChangePassword: s.MustChangePassword}
	if p.Schools, err = Schools(ctx, q, s.UserID); err != nil {
		return nil, err
	}
	for i := range p.Schools {
		if s.ActiveSchoolID != nil && p.Schools[i].SchoolID == *s.ActiveSchoolID {
			p.Active = &p.Schools[i]
		}
	}
	return p, nil
}

// Schools needs the user to be set as the actor first, or it finds nothing.
func Schools(ctx context.Context, q *sqlc.Queries, user uuid.UUID) ([]Membership, error) {
	rows, err := q.ListMemberships(ctx, user)
	if err != nil {
		return nil, err
	}
	var out []Membership
	for _, r := range rows {
		i := slices.IndexFunc(out, func(m Membership) bool { return m.SchoolID == r.SchoolID })
		if i < 0 {
			out = append(out, Membership{SchoolID: r.SchoolID, Name: r.Name, Look: Look{r.Colours, r.Menu, r.Corners, r.Motto, r.Logo}})
			i = len(out) - 1
		}
		out[i].Roles = append(out[i].Roles, r.Role)
		out[i].Duties = append(out[i].Duties, r.Duties...)
	}
	return out, nil
}
