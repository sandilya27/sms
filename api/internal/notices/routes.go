// Package notices holds announcements and each person's notifications.
package notices

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/jobs"
	"github.com/sandilya27/sms/api/internal/people"
)

type Announcement struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Audience  string    `json:"audience" enum:"everyone,staff,families,section"`
	Section   string    `json:"section"`
	Emailed   bool      `json:"emailed"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
}
type AnnouncementPage struct {
	Total         int64          `json:"total"`
	Announcements []Announcement `json:"announcements" nullable:"false"`
}
type Notification struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Href      string    `json:"href"`
	CreatedAt time.Time `json:"createdAt"`
	Read      bool      `json:"read"`
}
type Unread struct {
	Count int64 `json:"count"`
}

func Routes(r httpapi.Router, queue *jobs.Client) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/announcements", Permission: "announcements:read", Summary: "Announcements for the caller, newest first"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Page int32 `query:"page" minimum:"1" maximum:"10000" default:"1"`
		}) (*httpapi.One[AnnouncementPage], error) {
			rows, err := sqlc.New(req.Tx).ListAnnouncements(ctx, sqlc.ListAnnouncementsParams{Scope: int32(req.Scope), Skip: (in.Page - 1) * 50})
			out := AnnouncementPage{Announcements: []Announcement{}}
			for _, a := range rows {
				out.Total = a.Total
				out.Announcements = append(out.Announcements, Announcement{a.ID, a.Title, a.Body, a.Audience, a.Section, a.Emailed, a.Author, a.CreatedAt})
			}
			return &httpapi.One[AnnouncementPage]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/announcements", Permission: "announcements:manage", Summary: "Post an announcement and notify its readers", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Title     string     `json:"title" minLength:"1" maxLength:"120" pattern:"\\S"`
				Body      string     `json:"body" minLength:"1" maxLength:"5000" pattern:"\\S"`
				Audience  string     `json:"audience" enum:"everyone,staff,families,section"`
				SectionID *uuid.UUID `json:"sectionId,omitempty" doc:"For the section audience: its students, guardians and teachers"`
				Email     bool       `json:"email,omitempty" doc:"Also send it by email"`
			}
		}) (*httpapi.One[people.Created], error) {
			b := in.Body
			if (b.Audience == "section") != (b.SectionID != nil) {
				return nil, httpapi.Invalid(map[string]string{"sectionId": "is needed when the announcement is for one section, and only then"})
			}
			q := sqlc.New(req.Tx)
			id, err := q.CreateAnnouncement(ctx, sqlc.CreateAnnouncementParams{SchoolID: req.School, Title: strings.TrimSpace(b.Title), Body: strings.TrimSpace(b.Body),
				Audience: b.Audience, SectionID: b.SectionID, Emailed: b.Email})
			if err != nil {
				return nil, err
			}
			if err := q.NotifyAnnouncement(ctx, id); err != nil {
				return nil, err
			}
			if b.Email {
				_, err = queue.InsertTx(ctx, req.Tx, jobs.Announcement{SchoolID: req.School, AnnouncementID: id}, nil)
			}
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/announcements/{id}", Permission: "announcements:manage", Summary: "Remove an announcement. Emails already sent can't be taken back", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if err := q.WithdrawNotifications(ctx, "announcement:"+in.ID.String()); err != nil {
				return nil, err
			}
			return httpapi.Changed(q.DeleteAnnouncement(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/notifications", Permission: "notifications:read", Summary: "The caller's latest 50 notifications"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.List[Notification], error) {
			rows, err := sqlc.New(req.Tx).ListNotifications(ctx)
			out := []Notification{}
			for _, n := range rows {
				out = append(out, Notification(n))
			}
			return &httpapi.List[Notification]{Body: out}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/notifications/unread", Permission: "notifications:read", Summary: "How many notifications are unread"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.One[Unread], error) {
			n, err := sqlc.New(req.Tx).CountUnread(ctx)
			return &httpapi.One[Unread]{Body: Unread{n}}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/notifications/read", Permission: "notifications:read", Summary: "Mark every notification as read", Status: 204},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.None, error) {
			return nil, sqlc.New(req.Tx).MarkAllRead(ctx)
		})
}
