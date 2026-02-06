// Package platform is the Super Admin console.
package platform

import (
	"context"

	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type PlatformSchool struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Code    string    `json:"code"`
	Colours string    `json:"colours"`
	Status  string    `json:"status" enum:"active,suspended"`
	People  int64     `json:"people"`
}

func Routes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/platform/schools", Permission: "platform_schools:read", Summary: "List every school"},
		func(ctx context.Context, req *httpapi.Request, _ *struct{}) (*struct {
			Body []PlatformSchool `nullable:"false"`
		}, error) {
			rows, err := sqlc.New(req.Tx).ListSchools(ctx)
			if err != nil {
				return nil, err
			}
			schools := []PlatformSchool{}
			for _, s := range rows {
				schools = append(schools, PlatformSchool(s))
			}
			return &struct {
				Body []PlatformSchool `nullable:"false"`
			}{schools}, nil
		})
}
