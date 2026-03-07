package people

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type PromotionStudent struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	AdmissionNo   string     `json:"admissionNo"`
	NextSectionID *uuid.UUID `json:"nextSectionId" doc:"Where they already have a place next year"`
	Percent       *float64   `json:"percent" doc:"From the latest published report card this year"`
	Passed        *bool      `json:"passed"`
	Exam          string     `json:"exam"`
}
type PromotionSection struct {
	ID       uuid.UUID `json:"id"`
	Section  string    `json:"section"`
	Repeats  bool      `json:"repeats" doc:"The same class again"`
	Capacity int32     `json:"capacity"`
	Students int64     `json:"students"`
}
type Promotion struct {
	Section    string             `json:"section"`
	Year       string             `json:"year"`
	Class      string             `json:"class"`
	NextYearID *uuid.UUID         `json:"nextYearId"`
	NextYear   string             `json:"nextYear"`
	NextClass  string             `json:"nextClass" doc:"Empty for the school's highest class"`
	Sections   []PromotionSection `json:"sections" nullable:"false" doc:"Next year's sections of this class and the one above"`
	Students   []PromotionStudent `json:"students" nullable:"false"`
}

func promotionRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/sections/{id}/promotion", Permission: "students:manage", Summary: "What is needed to move a section to next year"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Promotion], error) {
			q := sqlc.New(req.Tx)
			p, err := q.GetPromotion(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := Promotion{Section: p.Section, Year: p.Year, Class: p.Class, NextYearID: p.NextYearID, NextYear: p.NextYear, NextClass: p.NextClass,
				Sections: []PromotionSection{}, Students: []PromotionStudent{}}
			if p.NextYearID != nil {
				sections, err := q.ListPromotionSections(ctx, sqlc.ListPromotionSectionsParams{ClassID: p.ClassID, NextClassID: p.NextClassID, YearID: *p.NextYearID})
				if err != nil {
					return nil, err
				}
				for _, s := range sections {
					out.Sections = append(out.Sections, PromotionSection(s))
				}
			}
			students, err := q.ListPromotionStudents(ctx, sqlc.ListPromotionStudentsParams{SectionID: in.ID, NextYearID: p.NextYearID})
			if err != nil {
				return nil, err
			}
			for _, s := range students {
				row := PromotionStudent{ID: s.ID, Name: s.Name, AdmissionNo: s.AdmissionNo, NextSectionID: s.NextSectionID}
				if s.Card != nil {
					var card struct {
						Percent float64
						Passed  bool
						Exam    string
					}
					if err := json.Unmarshal(s.Card, &card); err != nil {
						return nil, err
					}
					row.Percent, row.Passed, row.Exam = &card.Percent, &card.Passed, card.Exam
				}
				out.Students = append(out.Students, row)
			}
			return &httpapi.One[Promotion]{Body: out}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/sections/{id}/promotion", Permission: "students:manage", Summary: "Give students their place next year, or record that they have left", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Students []struct {
					ID        uuid.UUID  `json:"id"`
					SectionID *uuid.UUID `json:"sectionId,omitempty" doc:"Next year's section. The same class again means repeating"`
					Leaving   bool       `json:"leaving"`
				} `json:"students" minItems:"1" maxItems:"200" nullable:"false"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			p, err := q.GetPromotion(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			students, err := q.ListPromotionStudents(ctx, sqlc.ListPromotionStudentsParams{SectionID: in.ID, NextYearID: p.NextYearID})
			if err != nil {
				return nil, err
			}
			targets := []uuid.UUID{}
			for _, s := range in.Body.Students {
				if !slices.ContainsFunc(students, func(x sqlc.ListPromotionStudentsRow) bool { return x.ID == s.ID }) {
					return nil, huma.Error409Conflict("The students in this section have changed. Open the page again.")
				}
				if s.Leaving == (s.SectionID != nil) {
					return nil, huma.Error422UnprocessableEntity("Choose a section for each student, or mark them as leaving.")
				}
				if s.SectionID != nil {
					targets = append(targets, *s.SectionID)
				}
			}
			// Always locked in the same order, so two people promoting at once wait instead of failing.
			slices.SortFunc(targets, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
			targets = slices.Compact(targets)
			var open []sqlc.ListPromotionSectionsRow
			if len(targets) > 0 {
				if p.NextYearID == nil {
					return nil, huma.Error409Conflict("Add the next academic year first.")
				}
				open, err = q.ListPromotionSections(ctx, sqlc.ListPromotionSectionsParams{ClassID: p.ClassID, NextClassID: p.NextClassID, YearID: *p.NextYearID})
				if err != nil {
					return nil, err
				}
				for _, id := range targets {
					if !slices.ContainsFunc(open, func(x sqlc.ListPromotionSectionsRow) bool { return x.ID == id }) {
						return nil, huma.Error409Conflict("Students can only move to the next class, or repeat this one.")
					}
					if _, err := q.LockSection(ctx, id); err != nil {
						return nil, err
					}
				}
			}
			for _, s := range in.Body.Students {
				if s.Leaving {
					if err := q.MarkStudentLeft(ctx, s.ID); err != nil {
						return nil, err
					}
					err = q.RemoveStudentRole(ctx, s.ID)
				} else {
					err = q.Enroll(ctx, sqlc.EnrollParams{SchoolID: req.School, StudentID: s.ID, YearID: *p.NextYearID, SectionID: *s.SectionID})
				}
				if err != nil {
					return nil, err
				}
			}
			if len(targets) == 0 {
				return nil, nil
			}
			open, err = q.ListPromotionSections(ctx, sqlc.ListPromotionSectionsParams{ClassID: p.ClassID, NextClassID: p.NextClassID, YearID: *p.NextYearID})
			for _, s := range open {
				if slices.Contains(targets, s.ID) && s.Students > int64(s.Capacity) {
					return nil, huma.Error409Conflict(fmt.Sprintf("%s has %d seats, and this would put %d students in it.", s.Section, s.Capacity, s.Students))
				}
			}
			return nil, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/academic-years/{id}/copy-sections", Permission: "classes:manage", Summary: "Copy the sections of the year before into this one", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			n, err := sqlc.New(req.Tx).CopySections(ctx, in.ID)
			if err == nil && n == 0 {
				err = huma.Error409Conflict("There is nothing to copy. The year before has no sections, or they are already here.")
			}
			return nil, err
		})
}
