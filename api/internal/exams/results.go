package exams

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type Band struct {
	Name string  `json:"name" minLength:"1" maxLength:"6"`
	From float64 `json:"from" minimum:"0" maximum:"100" doc:"The lowest percentage that earns it"`
}
type Scale struct {
	Bands       []Band `json:"bands" minItems:"1" maxItems:"15" nullable:"false" doc:"Best first. The last starts at 0"`
	PassPercent int32  `json:"passPercent" minimum:"0" maximum:"100"`
}

// The bands CBSE schools use.
var defaultScale = Scale{PassPercent: 33, Bands: []Band{{"A1", 91}, {"A2", 81}, {"B1", 71}, {"B2", 61}, {"C1", 51}, {"C2", 41}, {"D", 33}, {"E", 0}}}

func (s Scale) grade(percent float64) string {
	for _, b := range s.Bands {
		if percent >= b.From {
			return b.Name
		}
	}
	return ""
}

func (s Scale) check() map[string]string {
	bad, seen := map[string]string{}, map[string]bool{}
	for i, b := range s.Bands {
		name := strings.TrimSpace(b.Name)
		if name == "" || seen[name] {
			bad[fmt.Sprintf("bands[%d].name", i)] = "must be filled in, and different from the others"
		}
		seen[name] = true
		s.Bands[i].Name = name
		if i > 0 && b.From >= s.Bands[i-1].From {
			bad[fmt.Sprintf("bands[%d].from", i)] = "must be lower than the grade above it"
		}
	}
	if last := len(s.Bands) - 1; s.Bands[last].From != 0 {
		bad[fmt.Sprintf("bands[%d].from", last)] = "must be 0, so that every mark has a grade"
	}
	return bad
}

type SubjectResult struct {
	Subject     string   `json:"subject"`
	MaxMarks    int32    `json:"maxMarks"`
	InternalMax int32    `json:"internalMax"`
	Absent      bool     `json:"absent"`
	Score       *float64 `json:"score"`
	Internal    *float64 `json:"internal"`
	Total       float64  `json:"total"`
	Grade       string   `json:"grade"`
	Passed      bool     `json:"passed"`
	Entered     bool     `json:"entered"`
}
type Result struct {
	Subjects []SubjectResult `json:"subjects" nullable:"false"`
	Total    float64         `json:"total"`
	OutOf    int32           `json:"outOf"`
	Percent  float64         `json:"percent"`
	Grade    string          `json:"grade"`
	Passed   bool            `json:"passed" doc:"True when every subject is passed"`
	Complete bool            `json:"complete" doc:"False while marks are still missing"`
}

// Card is everything printed on a report card, exactly as it was when published.
type Card struct {
	School       string `json:"school"`
	Address      string `json:"address"`
	Exam         string `json:"exam"`
	Year         string `json:"year"`
	Section      string `json:"section"`
	Student      string `json:"student"`
	AdmissionNo  string `json:"admissionNo"`
	DateOfBirth  string `json:"dateOfBirth"`
	Guardians    string `json:"guardians"`
	ClassTeacher string `json:"classTeacher"`
	Result
	Days     int64   `json:"days" doc:"Days with attendance taken, up to publishing"`
	Attended float64 `json:"attended"`
	Remark   string  `json:"remark"`
	IssuedOn string  `json:"issuedOn"`
	Scale    Scale   `json:"scale"`
}

// percentOf rounds to one decimal, the way it is shown, so a grade never disagrees with its percentage.
func percentOf(total float64, outOf int32) float64 {
	return math.Round(total/float64(outOf)*1000) / 10
}

func (s Scale) result(rows []sqlc.ListResultMarksRow) Result {
	r := Result{Subjects: []SubjectResult{}, Passed: true, Complete: true}
	for _, m := range rows {
		j := SubjectResult{Subject: m.Subject, MaxMarks: m.MaxMarks, InternalMax: m.InternalMax, Absent: m.Absent, Score: m.Score, Internal: m.Internal,
			Entered: (m.Absent || m.Score != nil) && (m.InternalMax == 0 || m.Internal != nil)}
		if m.Score != nil {
			j.Total += *m.Score
		}
		if m.Internal != nil {
			j.Total += *m.Internal
		}
		if j.Entered {
			percent := percentOf(j.Total, m.MaxMarks+m.InternalMax)
			j.Grade, j.Passed = s.grade(percent), percent >= float64(s.PassPercent)
			r.Total += j.Total
			r.OutOf += m.MaxMarks + m.InternalMax
		}
		r.Passed = r.Passed && j.Passed
		r.Complete = r.Complete && j.Entered
		r.Subjects = append(r.Subjects, j)
	}
	if r.OutOf > 0 {
		r.Percent = percentOf(r.Total, r.OutOf)
		r.Grade = s.grade(r.Percent)
	}
	return r
}

func loadScale(ctx context.Context, q *sqlc.Queries, school uuid.UUID) (Scale, error) {
	row, err := q.GetGradeScale(ctx, school)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultScale, nil
	}
	if err != nil {
		return Scale{}, err
	}
	s := Scale{PassPercent: row.PassPercent}
	return s, json.Unmarshal(row.Bands, &s.Bands)
}

type studentResult struct {
	sqlc.ListResultStudentsRow
	Result Result
}

// loadResults works out everyone's results from the marks as they are now, for one section or all.
func loadResults(ctx context.Context, q *sqlc.Queries, school, exam uuid.UUID, section *uuid.UUID) ([]studentResult, error) {
	scale, err := loadScale(ctx, q, school)
	if err != nil {
		return nil, err
	}
	students, err := q.ListResultStudents(ctx, sqlc.ListResultStudentsParams{ExamID: exam, SectionID: section})
	if err != nil {
		return nil, err
	}
	rows, err := q.ListResultMarks(ctx, sqlc.ListResultMarksParams{ExamID: exam, SectionID: section})
	if err != nil {
		return nil, err
	}
	marks := map[uuid.UUID][]sqlc.ListResultMarksRow{}
	for _, m := range rows {
		marks[m.StudentID] = append(marks[m.StudentID], m)
	}
	out := make([]studentResult, len(students))
	for i, s := range students {
		out[i] = studentResult{s, scale.result(marks[s.ID])}
	}
	return out, nil
}

func scaleRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/grade-scale", Permission: "exams:read", Summary: "How percentages become grades"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.One[Scale], error) {
			s, err := loadScale(ctx, sqlc.New(req.Tx), req.School)
			return &httpapi.One[Scale]{Body: s}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/grade-scale", Permission: "exams:manage", Summary: "Change the grades. Published report cards stay as they are", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[Scale]) (*httpapi.None, error) {
			if err := httpapi.Invalid(in.Body.check()); err != nil {
				return nil, err
			}
			bands, err := json.Marshal(in.Body.Bands)
			if err != nil {
				return nil, err
			}
			return nil, sqlc.New(req.Tx).SaveGradeScale(ctx, sqlc.SaveGradeScaleParams{SchoolID: req.School, Bands: bands, PassPercent: in.Body.PassPercent})
		})
}
