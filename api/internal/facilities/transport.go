// Package facilities gives students a seat on a bus route and a bed in a hostel.
package facilities

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

type RouteRow struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Vehicle     string    `json:"vehicle"`
	Driver      string    `json:"driver"`
	DriverPhone string    `json:"driverPhone"`
	Seats       int32     `json:"seats"`
	Stops       int64     `json:"stops"`
	Riders      int64     `json:"riders"`
}
type StopInput struct {
	ID      *uuid.UUID `json:"id,omitempty" doc:"Leave out for a new stop"`
	Name    string     `json:"name" minLength:"1" maxLength:"80" pattern:"\\S" patternDescription:"a name"`
	Pickup  string     `json:"pickup" pattern:"^(([01][0-9]|2[0-3]):[0-5][0-9])?$" patternDescription:"a time such as 07:15"`
	Dropoff string     `json:"dropoff" pattern:"^(([01][0-9]|2[0-3]):[0-5][0-9])?$" patternDescription:"a time such as 15:40"`
}
type RouteInput struct {
	Name        string      `json:"name" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a name"`
	Vehicle     string      `json:"vehicle" maxLength:"30"`
	Seats       int32       `json:"seats" minimum:"1" maximum:"200"`
	Driver      string      `json:"driver" maxLength:"120"`
	DriverPhone string      `json:"driverPhone" maxLength:"20"`
	Stops       []StopInput `json:"stops" nullable:"false" minItems:"1" maxItems:"60" doc:"In the order the bus reaches them. A stop left out is removed"`
}
type RouteStop struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Pickup  string    `json:"pickup"`
	Dropoff string    `json:"dropoff"`
	Riders  int64     `json:"riders"`
}
type BusRoute struct {
	ID          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Vehicle     string      `json:"vehicle"`
	Seats       int32       `json:"seats"`
	Driver      string      `json:"driver"`
	DriverPhone string      `json:"driverPhone"`
	Stops       []RouteStop `json:"stops" nullable:"false"`
}
type Ride struct {
	ID            uuid.UUID `json:"id"`
	StudentID     uuid.UUID `json:"studentId"`
	Student       string    `json:"student"`
	AdmissionNo   string    `json:"admissionNo"`
	Section       string    `json:"section"`
	RouteID       uuid.UUID `json:"routeId"`
	Route         string    `json:"route"`
	Vehicle       string    `json:"vehicle"`
	Driver        string    `json:"driver"`
	DriverPhone   string    `json:"driverPhone"`
	StopID        uuid.UUID `json:"stopId"`
	Stop          string    `json:"stop"`
	Pickup        string    `json:"pickup"`
	Dropoff       string    `json:"dropoff"`
	StartedOn     string    `json:"startedOn"`
	Guardian      string    `json:"guardian" doc:"Only for the people who run transport"`
	GuardianPhone string    `json:"guardianPhone"`
}
type Placeable struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	AdmissionNo string    `json:"admissionNo"`
	Section     string    `json:"section"`
	NowIn       string    `json:"nowIn" doc:"The route or room they have now"`
}
type SearchInput struct {
	Search string `query:"search" required:"true" minLength:"2" maxLength:"100"`
}

func Routes(r httpapi.Router) {
	transportRoutes(r)
	hostelRoutes(r)
}

// phone tidies an optional mobile number in place.
func phone(field string, v *string) error {
	if strings.TrimSpace(*v) == "" {
		*v = ""
		return nil
	}
	tidy, ok := people.Phone(*v)
	if !ok {
		return httpapi.Invalid(map[string]string{field: "must be a 10-digit Indian mobile number"})
	}
	*v = tidy
	return nil
}

// optional reads an id that may be missing from the address.
func optional(raw string) (*uuid.UUID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, pgx.ErrNoRows
	}
	return &id, nil
}

func activeStudent(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (sqlc.LockActiveStudentRow, error) {
	s, err := q.LockActiveStudent(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = huma.Error409Conflict("That student has left the school.")
	}
	return s, err
}

func findPlaceable(ctx context.Context, req *httpapi.Request, kind, search string) (*httpapi.List[Placeable], error) {
	rows, err := sqlc.New(req.Tx).FindPlaceable(ctx, sqlc.FindPlaceableParams{Kind: kind, Search: strings.TrimSpace(search)})
	out := []Placeable{}
	for _, s := range rows {
		out = append(out, Placeable(s))
	}
	return &httpapi.List[Placeable]{Body: out}, err
}

// SetRide gives a student a seat from a stop, and gives up the one they had.
func SetRide(ctx context.Context, q *sqlc.Queries, school, student, stop uuid.UUID, today string) (uuid.UUID, error) {
	id, err := q.StopRoute(ctx, stop)
	if err != nil {
		return id, err
	}
	route, err := q.LockRoute(ctx, id) // so two people can't take the last seat
	if err != nil {
		return id, err
	}
	if _, err := activeStudent(ctx, q, student); err != nil {
		return id, err
	}
	if err := q.EndRides(ctx, sqlc.EndRidesParams{StudentID: student, Today: today}); err != nil {
		return id, err
	}
	n, err := q.CountRiders(ctx, id)
	if err != nil {
		return id, err
	}
	if n >= int64(route.Seats) {
		return id, huma.Error409Conflict(fmt.Sprintf("%s is full. It has %d seats.", route.Name, route.Seats))
	}
	return q.AddRide(ctx, sqlc.AddRideParams{SchoolID: school, StudentID: student, RouteID: id, StopID: &stop, StartedOn: today})
}

// saveStops makes a route's stops match the list. A stop that students still use can't go.
func saveStops(ctx context.Context, q *sqlc.Queries, school, route uuid.UUID, stops []StopInput) error {
	old, err := q.ListStops(ctx, route)
	if err != nil {
		return err
	}
	for _, o := range old {
		if slices.ContainsFunc(stops, func(s StopInput) bool { return s.ID != nil && *s.ID == o.ID }) {
			continue
		}
		if o.Riders > 0 {
			return huma.Error409Conflict(fmt.Sprintf("%d students use %s. Move them to another stop first.", o.Riders, o.Name))
		}
		if err := q.DeleteStop(ctx, o.ID); err != nil {
			return err
		}
	}
	for i, s := range stops {
		s.Name = strings.TrimSpace(s.Name)
		if s.ID == nil {
			err = q.AddStop(ctx, sqlc.AddStopParams{SchoolID: school, RouteID: route, Position: int32(i), Name: s.Name, Pickup: s.Pickup, Dropoff: s.Dropoff})
		} else {
			_, err = httpapi.Changed(q.UpdateStop(ctx, sqlc.UpdateStopParams{ID: *s.ID, RouteID: route, Position: int32(i), Name: s.Name, Pickup: s.Pickup, Dropoff: s.Dropoff}))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// AddRoute saves a new route with its stops.
func AddRoute(ctx context.Context, q *sqlc.Queries, school uuid.UUID, b RouteInput) (uuid.UUID, error) {
	if err := phone("driverPhone", &b.DriverPhone); err != nil {
		return uuid.Nil, err
	}
	id, err := q.CreateRoute(ctx, sqlc.CreateRouteParams{SchoolID: school, Name: strings.TrimSpace(b.Name), Vehicle: strings.TrimSpace(b.Vehicle), Seats: b.Seats, Driver: strings.TrimSpace(b.Driver), DriverPhone: b.DriverPhone})
	if err != nil {
		return id, err
	}
	return id, saveStops(ctx, q, school, id, b.Stops)
}

func transportRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/routes", Permission: "transport:report", Summary: "Bus routes with their free seats"},
		func(ctx context.Context, req *httpapi.Request, _ *struct{}) (*httpapi.List[RouteRow], error) {
			rows, err := sqlc.New(req.Tx).ListRoutes(ctx)
			out := []RouteRow{}
			for _, x := range rows {
				out = append(out, RouteRow(x))
			}
			return &httpapi.List[RouteRow]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/routes/{id}", Permission: "transport:report", Summary: "One route and its stops"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[BusRoute], error) {
			q := sqlc.New(req.Tx)
			x, err := q.GetRoute(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := BusRoute{x.ID, x.Name, x.Vehicle, x.Seats, x.Driver, x.DriverPhone, []RouteStop{}}
			stops, err := q.ListStops(ctx, in.ID)
			for _, s := range stops {
				out.Stops = append(out.Stops, RouteStop(s))
			}
			return &httpapi.One[BusRoute]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/routes", Permission: "transport:manage", Summary: "Add a route", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[RouteInput]) (*httpapi.One[people.Created], error) {
			id, err := AddRoute(ctx, sqlc.New(req.Tx), req.School, in.Body)
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/routes/{id}", Permission: "transport:manage", Summary: "Change a route and its stops", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body RouteInput
		}) (*httpapi.None, error) {
			b, q := in.Body, sqlc.New(req.Tx)
			if err := phone("driverPhone", &b.DriverPhone); err != nil {
				return nil, err
			}
			if _, err := q.LockRoute(ctx, in.ID); err != nil {
				return nil, err
			}
			if n, err := q.CountRiders(ctx, in.ID); err != nil {
				return nil, err
			} else if n > int64(b.Seats) {
				return nil, httpapi.Invalid(map[string]string{"seats": fmt.Sprintf("must be at least %d, for the students on it now", n)})
			}
			if err := q.UpdateRoute(ctx, sqlc.UpdateRouteParams{ID: in.ID, Name: strings.TrimSpace(b.Name), Vehicle: strings.TrimSpace(b.Vehicle), Seats: b.Seats, Driver: strings.TrimSpace(b.Driver), DriverPhone: b.DriverPhone}); err != nil {
				return nil, err
			}
			return nil, saveStops(ctx, q, req.School, in.ID, b.Stops)
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/routes/{id}", Permission: "transport:manage", Summary: "Remove a route nobody uses now", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := q.LockRoute(ctx, in.ID); err != nil {
				return nil, err
			}
			if n, err := q.CountRiders(ctx, in.ID); err != nil {
				return nil, err
			} else if n > 0 {
				return nil, huma.Error409Conflict(fmt.Sprintf("%d students use this route. Move them first.", n))
			}
			return nil, q.DeleteRoute(ctx, in.ID)
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/transport/students", Permission: "transport:manage", Summary: "Find a student to give a seat"},
		func(ctx context.Context, req *httpapi.Request, in *struct{ SearchInput }) (*httpapi.List[Placeable], error) {
			return findPlaceable(ctx, req, "transport", in.Search)
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/rides", Permission: "transport:read", Summary: "Who travels on which route. Families see their own"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			StudentID string `query:"studentId" format:"uuid"`
			RouteID   string `query:"routeId" format:"uuid"`
		}) (*httpapi.List[Ride], error) {
			p := sqlc.ListRidesParams{Scope: int32(req.Scope)}
			var err error
			if p.StudentID, err = optional(in.StudentID); err != nil {
				return nil, err
			}
			if p.RouteID, err = optional(in.RouteID); err != nil {
				return nil, err
			}
			rows, err := sqlc.New(req.Tx).ListRides(ctx, p)
			out := []Ride{}
			for _, x := range rows {
				out = append(out, Ride(x))
			}
			return &httpapi.List[Ride]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/rides", Permission: "transport:manage", Summary: "Give a student a seat, or move them to another stop", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				StudentID uuid.UUID `json:"studentId"`
				StopID    uuid.UUID `json:"stopId"`
			}
		}) (*httpapi.One[people.Created], error) {
			id, err := SetRide(ctx, sqlc.New(req.Tx), req.School, in.Body.StudentID, in.Body.StopID, people.Today())
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/rides/{id}", Permission: "transport:manage", Summary: "Free a student's seat from today", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).EndRide(ctx, sqlc.EndRideParams{ID: in.ID, Today: people.Today()}))
		})
}
