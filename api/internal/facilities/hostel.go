package facilities

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

type HostelRow struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind" enum:"girls,boys,mixed"`
	Warden      string    `json:"warden"`
	WardenPhone string    `json:"wardenPhone"`
	Rooms       int64     `json:"rooms"`
	Beds        int64     `json:"beds"`
	Taken       int64     `json:"taken"`
}
type HostelInput struct {
	Name        string `json:"name" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a name"`
	Kind        string `json:"kind" enum:"girls,boys,mixed"`
	Warden      string `json:"warden" maxLength:"120"`
	WardenPhone string `json:"wardenPhone" maxLength:"20"`
}
type Room struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Beds  int32     `json:"beds"`
	Taken int64     `json:"taken"`
}
type Hostel struct {
	ID uuid.UUID `json:"id"`
	HostelInput
	Rooms []Room `json:"rooms" nullable:"false"`
}
type NewRooms struct {
	Names []string `json:"names" nullable:"false" minItems:"1" maxItems:"100"`
	Beds  int32    `json:"beds" minimum:"1" maximum:"100" doc:"In each room"`
}
type Stay struct {
	ID          uuid.UUID `json:"id"`
	StudentID   uuid.UUID `json:"studentId"`
	Student     string    `json:"student"`
	AdmissionNo string    `json:"admissionNo"`
	Section     string    `json:"section"`
	HostelID    uuid.UUID `json:"hostelId"`
	Hostel      string    `json:"hostel"`
	Warden      string    `json:"warden"`
	WardenPhone string    `json:"wardenPhone"`
	RoomID      uuid.UUID `json:"roomId"`
	Room        string    `json:"room"`
	StartedOn   string    `json:"startedOn"`
	EndedOn     string    `json:"endedOn"`
}

// lockRoom holds the room's whole hostel, so beds, rooms and the kind of hostel can't change underneath.
func lockRoom(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (room sqlc.GetRoomRow, kind string, err error) {
	hostel, err := q.RoomHostel(ctx, id)
	if err != nil {
		return room, "", err
	}
	if kind, err = q.LockHostel(ctx, hostel); err != nil {
		return room, "", err
	}
	room, err = q.GetRoom(ctx, id)
	return room, kind, err
}

func wrongKind(kind, gender string) bool {
	return kind == "girls" && gender == "male" || kind == "boys" && gender == "female"
}

// MoveIn gives a student a bed from a day, and ends the stay they had.
func MoveIn(ctx context.Context, q *sqlc.Queries, school, student, room uuid.UUID, day string) (uuid.UUID, error) {
	if _, err := time.Parse(time.DateOnly, day); err != nil || day > people.Today() {
		return uuid.Nil, httpapi.Invalid(map[string]string{"startedOn": "must be today or earlier"})
	}
	if _, _, err := lockRoom(ctx, q, room); err != nil {
		return uuid.Nil, err
	}
	s, err := activeStudent(ctx, q, student)
	if err != nil {
		return uuid.Nil, err
	}
	last, err := q.LastStay(ctx, student)
	if err != nil {
		return uuid.Nil, err
	}
	if day < last {
		return uuid.Nil, httpapi.Invalid(map[string]string{"startedOn": "must not be before " + showDay(last) + ", when their last stay started or ended"})
	}
	if err := q.EndStays(ctx, sqlc.EndStaysParams{StudentID: student, Day: day}); err != nil {
		return uuid.Nil, err
	}
	r, kind, err := lockRoom(ctx, q, room) // counted again, as they may be moving within it
	if err != nil {
		return uuid.Nil, err
	}
	if wrongKind(kind, s.Gender) {
		return uuid.Nil, huma.Error409Conflict("This hostel is for " + kind + " only.")
	}
	if r.Taken >= int64(r.Beds) {
		return uuid.Nil, huma.Error409Conflict(fmt.Sprintf("Room %s is full. It has %d beds.", r.Name, r.Beds))
	}
	return q.AddStay(ctx, sqlc.AddStayParams{SchoolID: school, StudentID: student, RoomID: room, StartedOn: day})
}

func showDay(iso string) string {
	d, _ := time.Parse(time.DateOnly, iso)
	return d.Format("2 Jan 2006")
}

func AddRooms(ctx context.Context, q *sqlc.Queries, school, hostel uuid.UUID, in NewRooms) error {
	for _, typed := range in.Names {
		name := strings.TrimSpace(typed)
		if name == "" || len(name) > 20 {
			return httpapi.Invalid(map[string]string{"names": "must each be 1 to 20 characters"})
		}
		if n, err := q.AddRoom(ctx, sqlc.AddRoomParams{SchoolID: school, HostelID: hostel, Name: name, Beds: in.Beds}); err != nil {
			return err
		} else if n == 0 {
			return huma.Error409Conflict("There is already a room " + name + " here.")
		}
	}
	return nil
}

func hostelRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/hostels", Permission: "hostel:report", Summary: "Hostels with their free beds"},
		func(ctx context.Context, req *httpapi.Request, _ *struct{}) (*httpapi.List[HostelRow], error) {
			rows, err := sqlc.New(req.Tx).ListHostels(ctx)
			out := []HostelRow{}
			for _, h := range rows {
				out = append(out, HostelRow(h))
			}
			return &httpapi.List[HostelRow]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/hostels/{id}", Permission: "hostel:report", Summary: "One hostel and its rooms"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Hostel], error) {
			q := sqlc.New(req.Tx)
			h, err := q.GetHostel(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := Hostel{h.ID, HostelInput{h.Name, h.Kind, h.Warden, h.WardenPhone}, []Room{}}
			rooms, err := q.ListRooms(ctx, in.ID)
			for _, m := range rooms {
				out.Rooms = append(out.Rooms, Room(m))
			}
			return &httpapi.One[Hostel]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/hostels", Permission: "hostel:manage", Summary: "Add a hostel", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[HostelInput]) (*httpapi.One[people.Created], error) {
			b := in.Body
			if err := phone("wardenPhone", &b.WardenPhone); err != nil {
				return nil, err
			}
			id, err := sqlc.New(req.Tx).CreateHostel(ctx, sqlc.CreateHostelParams{SchoolID: req.School, Name: strings.TrimSpace(b.Name), Kind: b.Kind, Warden: strings.TrimSpace(b.Warden), WardenPhone: b.WardenPhone})
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/hostels/{id}", Permission: "hostel:manage", Summary: "Change a hostel's details", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body HostelInput
		}) (*httpapi.None, error) {
			b, q := in.Body, sqlc.New(req.Tx)
			if err := phone("wardenPhone", &b.WardenPhone); err != nil {
				return nil, err
			}
			if _, err := q.LockHostel(ctx, in.ID); err != nil {
				return nil, err
			}
			if n, err := q.HostelOccupants(ctx, in.ID); err != nil {
				return nil, err
			} else if b.Kind == "girls" && n.Boys > 0 || b.Kind == "boys" && n.Girls > 0 {
				return nil, httpapi.Invalid(map[string]string{"kind": "doesn't fit the students living here now"})
			}
			return nil, q.UpdateHostel(ctx, sqlc.UpdateHostelParams{ID: in.ID, Name: strings.TrimSpace(b.Name), Kind: b.Kind, Warden: strings.TrimSpace(b.Warden), WardenPhone: b.WardenPhone})
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/hostels/{id}", Permission: "hostel:manage", Summary: "Remove an empty hostel", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := q.LockHostel(ctx, in.ID); err != nil {
				return nil, err
			}
			if n, err := q.HostelOccupants(ctx, in.ID); err != nil {
				return nil, err
			} else if n.People > 0 {
				return nil, huma.Error409Conflict(fmt.Sprintf("%d students live here. Move them out first.", n.People))
			}
			return nil, q.DeleteHostel(ctx, in.ID)
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/hostels/{id}/rooms", Permission: "hostel:manage", Summary: "Add rooms", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body NewRooms
		}) (*httpapi.None, error) {
			return nil, AddRooms(ctx, sqlc.New(req.Tx), req.School, in.ID, in.Body)
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/rooms/{id}", Permission: "hostel:manage", Summary: "Change a room's name or beds", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Name string `json:"name" minLength:"1" maxLength:"20" pattern:"\\S" patternDescription:"a name"`
				Beds int32  `json:"beds" minimum:"1" maximum:"100"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			room, _, err := lockRoom(ctx, q, in.ID)
			if err != nil {
				return nil, err
			}
			if int64(in.Body.Beds) < room.Taken {
				return nil, httpapi.Invalid(map[string]string{"beds": fmt.Sprintf("must be at least %d, for the students in it now", room.Taken)})
			}
			return nil, q.UpdateRoom(ctx, sqlc.UpdateRoomParams{ID: in.ID, Name: strings.TrimSpace(in.Body.Name), Beds: in.Body.Beds})
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/rooms/{id}", Permission: "hostel:manage", Summary: "Remove an empty room", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			room, _, err := lockRoom(ctx, q, in.ID)
			if err != nil {
				return nil, err
			}
			if room.Taken > 0 {
				return nil, huma.Error409Conflict("Students live in this room. Move them out first.")
			}
			return nil, q.DeleteRoom(ctx, in.ID)
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/hostel/students", Permission: "hostel:manage", Summary: "Find a student to give a bed"},
		func(ctx context.Context, req *httpapi.Request, in *struct{ SearchInput }) (*httpapi.List[Placeable], error) {
			return findPlaceable(ctx, req, "hostel", in.Search)
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/stays", Permission: "hostel:read", Summary: "Who lives in which room. Families see their own"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			StudentID string `query:"studentId" format:"uuid"`
			HostelID  string `query:"hostelId" format:"uuid"`
			Past      bool   `query:"past" doc:"Finished stays instead, latest first"`
		}) (*httpapi.List[Stay], error) {
			p := sqlc.ListStaysParams{Scope: int32(req.Scope), Past: in.Past}
			var err error
			if p.StudentID, err = optional(in.StudentID); err != nil {
				return nil, err
			}
			if p.HostelID, err = optional(in.HostelID); err != nil {
				return nil, err
			}
			rows, err := sqlc.New(req.Tx).ListStays(ctx, p)
			out := []Stay{}
			for _, x := range rows {
				out = append(out, Stay(x))
			}
			return &httpapi.List[Stay]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/stays", Permission: "hostel:manage", Summary: "Move a student in, or to another room", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				StudentID uuid.UUID `json:"studentId"`
				RoomID    uuid.UUID `json:"roomId"`
				StartedOn string    `json:"startedOn"`
			}
		}) (*httpapi.One[people.Created], error) {
			id, err := MoveIn(ctx, sqlc.New(req.Tx), req.School, in.Body.StudentID, in.Body.RoomID, in.Body.StartedOn)
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/stays/{id}/end", Permission: "hostel:manage", Summary: "Move a student out", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				EndedOn string `json:"endedOn"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			started, err := q.LockStay(ctx, in.ID)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, huma.Error409Conflict("This student has already moved out.")
			}
			if err != nil {
				return nil, err
			}
			day := in.Body.EndedOn
			if _, err := time.Parse(time.DateOnly, day); err != nil || day < started || day > people.Today() {
				return nil, httpapi.Invalid(map[string]string{"endedOn": "must be between " + showDay(started) + " and today"})
			}
			return nil, q.EndStay(ctx, sqlc.EndStayParams{ID: in.ID, Day: day})
		})
}
