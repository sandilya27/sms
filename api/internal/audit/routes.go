// Package audit shows a school its own change history.
package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type AuditEntry struct {
	ID        int64          `json:"id"`
	At        time.Time      `json:"at"`
	User      *string        `json:"user,omitempty"`
	Action    string         `json:"action"`
	Table     *string        `json:"table,omitempty"`
	Old       map[string]any `json:"old,omitempty"`
	New       map[string]any `json:"new,omitempty"`
	RequestID *string        `json:"requestId,omitempty"`
}

func Routes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/audit-logs", Permission: "audit_logs:read", Summary: "List changes, newest first, 50 at a time"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Before int64 `query:"before" doc:"Show entries older than this ID"`
		}) (*struct {
			Body []AuditEntry `nullable:"false"`
		}, error) {
			rows, err := sqlc.New(req.Tx).ListAuditLogs(ctx, in.Before)
			if err != nil {
				return nil, err
			}
			entries := []AuditEntry{}
			for _, a := range rows {
				e := AuditEntry{ID: a.ID, At: a.CreatedAt, User: a.UserName, Action: a.Action, Table: a.TableName, RequestID: a.RequestID}
				for raw, to := range map[*json.RawMessage]*map[string]any{&a.OldRow: &e.Old, &a.NewRow: &e.New} {
					if len(*raw) > 0 {
						if err := json.Unmarshal(*raw, to); err != nil {
							return nil, err
						}
					}
				}
				entries = append(entries, e)
			}
			return &struct {
				Body []AuditEntry `nullable:"false"`
			}{entries}, nil
		})
}
