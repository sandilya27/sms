// Package academics holds years, classes, sections and subjects.
package academics

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type AcademicYear struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	StartsOn string    `json:"startsOn" format:"date"`
	EndsOn   string    `json:"endsOn" format:"date"`
}

func Routes(r httpapi.Router) {
	classRoutes(r)
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/academic-years", Permission: "academic_years:read", Summary: "List academic years"},
		func(ctx context.Context, req *httpapi.Request, _ *struct{}) (*struct {
			Body []AcademicYear `nullable:"false"`
		}, error) {
			rows, err := sqlc.New(req.Tx).ListAcademicYears(ctx)
			if err != nil {
				return nil, err
			}
			years := []AcademicYear{}
			for _, y := range rows {
				years = append(years, AcademicYear{y.ID, y.Name, y.StartsOn, y.EndsOn})
			}
			return &struct {
				Body []AcademicYear `nullable:"false"`
			}{years}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/academic-years", Permission: "academic_years:create", Summary: "Add an academic year", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Name     string `json:"name" minLength:"1" maxLength:"40" pattern:"\\S"`
				StartsOn string `json:"startsOn" format:"date"`
				EndsOn   string `json:"endsOn" format:"date"`
			}
		}) (*struct{ Body AcademicYear }, error) {
			b := in.Body
			if b.EndsOn <= b.StartsOn { // ISO dates sort as text
				return nil, huma.Error422UnprocessableEntity("The end date must be after the start date.")
			}
			id, err := sqlc.New(req.Tx).CreateAcademicYear(ctx, sqlc.CreateAcademicYearParams{
				SchoolID: req.School, Name: b.Name, StartsOn: b.StartsOn, EndsOn: b.EndsOn,
			})
			if err != nil {
				return nil, err
			}
			return &struct{ Body AcademicYear }{AcademicYear{id, b.Name, b.StartsOn, b.EndsOn}}, nil
		})
}
