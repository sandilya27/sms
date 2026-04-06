package fees

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

// Checkout is what a gateway is asked to collect. It must send the attempt back in its webhook.
type Checkout struct {
	SchoolID  uuid.UUID `json:"schoolId"`
	AttemptID uuid.UUID `json:"attemptId"`
	InvoiceID uuid.UUID `json:"invoiceId"`
	Amount    int64     `json:"amount"`
	Title     string    `json:"title"`
}

// Event is what a gateway says happened.
type Event struct {
	ID        string    `json:"id"`
	AttemptID uuid.UUID `json:"attemptId"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"` // paid, failed or cancelled
	Reference string    `json:"reference"`
}

// Page is where the family pays.
type Page struct {
	ID      string // the gateway's own name for it
	URL     string
	Expires *time.Time // until then it can be offered again; nil for never
}

// Gateway is all a real payment provider has to do.
type Gateway interface {
	Name() string
	CreateCheckout(ctx context.Context, c Checkout) (Page, error)
	// ParseWebhook must check the signature, and fail unless it is right.
	// It returns errNotOurs for a genuine message that isn't about one of our payments.
	ParseWebhook(header http.Header, body []byte) (Event, error)
}

var errNotOurs = errors.New("not about one of our payments")

// mock stands in for a gateway. config refuses to use it in production.
type mock struct {
	origin string
	key    []byte
}

// gatewayOf finds how a school takes money online. The gateway is nil if it never has. It is
// not open once the school stops, but payments already begun can still finish.
func gatewayOf(ctx context.Context, cfg config.Config, q *sqlc.Queries, school uuid.UUID) (g Gateway, open bool, err error) {
	switch cfg.PaymentGateway {
	case "mock":
		return mock{cfg.WebOrigin, []byte(cfg.MockGatewayKey)}, true, nil
	case "razorpay":
		g, open, err := loadRazorpay(ctx, cfg, q, school)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		}
		return g, open, err
	}
	return nil, false, nil
}

func (m mock) Name() string { return "mock" }

// sign keeps page addresses and webhooks apart, so one can't be passed off as the other.
func (m mock) sign(kind string, data []byte) string {
	h := hmac.New(sha256.New, m.key)
	h.Write([]byte(kind + ":"))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func (m mock) CreateCheckout(_ context.Context, c Checkout) (Page, error) {
	data, err := json.Marshal(c)
	if err != nil {
		return Page{}, err
	}
	return Page{URL: m.origin + "/mock-checkout?token=" + url.QueryEscape(base64.RawURLEncoding.EncodeToString(data)+"."+m.sign("checkout", data))}, nil
}

func (m mock) open(token string) (c Checkout, err error) {
	raw, signature, _ := strings.Cut(token, ".")
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || !hmac.Equal([]byte(signature), []byte(m.sign("checkout", data))) {
		return c, huma.Error404NotFound("This payment link is not valid.")
	}
	return c, json.Unmarshal(data, &c)
}

const mockSignature = "X-Mock-Signature"

func (m mock) ParseWebhook(header http.Header, body []byte) (e Event, err error) {
	if !hmac.Equal([]byte(header.Get(mockSignature)), []byte(m.sign("event", body))) {
		return e, errors.New("wrong signature")
	}
	return e, json.Unmarshal(body, &e)
}

// Webhook reads the raw request, because the signature covers its exact bytes.
type Webhook struct {
	Gateway  string    `path:"gateway" maxLength:"30"`
	SchoolID uuid.UUID `path:"schoolId"`
	RawBody  []byte
	header   http.Header
}

func (w *Webhook) Resolve(ctx huma.Context) []error {
	w.header = http.Header{}
	ctx.EachHeader(func(name, value string) { w.header.Add(name, value) })
	return nil
}

var _ huma.Resolver = (*Webhook)(nil)

// receive checks a message from a gateway and records it.
func receive(ctx context.Context, r httpapi.Router, g Gateway, school uuid.UUID, requestID string, header http.Header, body []byte) error {
	e, err := g.ParseWebhook(header, body)
	if errors.Is(err, errNotOurs) {
		return nil // accepted, or the gateway would keep sending it
	}
	if err != nil {
		slog.Warn("payment webhook refused", "gateway", g.Name(), "school", school, "request_id", requestID, "error", err)
		return huma.Error401Unauthorized("The signature is wrong.")
	}
	if e.ID == "" || e.Status != "paid" && e.Status != "failed" && e.Status != "cancelled" {
		return huma.Error422UnprocessableEntity("Unknown event.")
	}
	return record(ctx, r.Pool, g, school, db.Actor{RequestID: requestID, Action: "payment.webhook"}, e)
}

// record is the only way an online payment is saved.
func record(ctx context.Context, pool *pgxpool.Pool, g Gateway, school uuid.UUID, actor db.Actor, e Event) error {
	return db.WithTenant(ctx, pool, school, actor, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		a, err := q.LockAttempt(ctx, e.AttemptID)
		if errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("payment message for an unknown attempt", "gateway", g.Name(), "school", school, "attempt", e.AttemptID)
			return nil // other software using the same gateway account; refusing it would make the gateway stop sending ours
		}
		if err != nil {
			return err
		}
		if a.Provider != g.Name() {
			return huma.Error409Conflict("That payment belongs to another gateway.")
		}
		if a.Amount != e.Amount {
			slog.Error("payment webhook has the wrong amount", "attempt", a.ID, "wanted", a.Amount, "got", e.Amount)
			return huma.Error409Conflict("The amount doesn't match.")
		}
		if n, err := q.SaveEvent(ctx, sqlc.SaveEventParams{SchoolID: school, Provider: g.Name(), EventID: e.ID, AttemptID: a.ID, Status: e.Status}); err != nil || n == 0 {
			return err // seen before
		}
		// A payment that went through is final, whatever arrives after it. One that failed may still go through.
		if a.Status == "paid" {
			return nil
		}
		if e.Status == "paid" {
			if e.Reference == "" {
				e.Reference = e.ID
			}
			// The money has already moved, so this is saved even if the invoice was paid or voided meanwhile. It then shows as overpaid.
			if _, err := Pay(ctx, tx, school, Payment{InvoiceID: a.InvoiceID, RequestID: a.ID, Amount: a.Amount, Method: "online", Reference: e.Reference, ReceivedOn: people.Today()}); err != nil {
				return err
			}
		}
		return q.SetAttempt(ctx, sqlc.SetAttemptParams{ID: a.ID, Status: e.Status})
	})
}

func gatewayRoutes(r httpapi.Router, cfg config.Config) {
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/invoices/{id}/checkout", Permission: "fees:pay", Summary: "Start paying an invoice's full balance online"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[CheckoutPage], error) {
			q := sqlc.New(req.Tx)
			g, open, err := gatewayOf(ctx, cfg, q, req.School)
			if err != nil {
				return nil, err
			}
			if !open {
				return nil, huma.Error409Conflict("This school doesn't take online payments yet.")
			}
			i, err := lockInvoice(ctx, q, in.ID, int32(req.Scope))
			if err != nil {
				return nil, err
			}
			if i.Balance <= 0 {
				return nil, huma.Error409Conflict("There is nothing left to pay on this invoice.")
			}
			out := &httpapi.One[CheckoutPage]{}
			out.Body.URL, err = q.OpenAttempt(ctx, sqlc.OpenAttemptParams{InvoiceID: i.ID, Amount: i.Balance, Provider: g.Name()})
			if !errors.Is(err, pgx.ErrNoRows) {
				return out, err
			}
			id, err := q.CreateAttempt(ctx, sqlc.CreateAttemptParams{SchoolID: req.School, InvoiceID: i.ID, Amount: i.Balance, Provider: g.Name()})
			if err != nil {
				return nil, err
			}
			// The attempt is saved before the gateway hears of it, so money can never arrive for one we don't know.
			req.AfterCommit = func(ctx context.Context) error {
				page, err := g.CreateCheckout(ctx, Checkout{SchoolID: req.School, AttemptID: id, InvoiceID: i.ID, Amount: i.Balance, Title: i.Title})
				if err != nil {
					slog.Error("payment page not made", "gateway", g.Name(), "school", req.School, "attempt", id, "error", err)
					return huma.Error502BadGateway("The payment page could not be opened. Nothing was taken. Try again in a few minutes, or pay at the school office.")
				}
				out.Body.URL = page.URL
				return db.WithTenant(ctx, r.Pool, req.School, db.Actor{UserID: req.Person.UserID, RequestID: req.RequestID, Action: "fees:pay"}, func(tx pgx.Tx) error {
					return sqlc.New(tx).SetAttemptPage(ctx, sqlc.SetAttemptPageParams{ID: id, GatewayID: page.ID, PageUrl: page.URL, ExpiresAt: page.Expires})
				})
			}
			return out, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payment-events/{gateway}/{schoolId}", Permission: httpapi.Public, Summary: "Signed messages from the payment gateway", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *Webhook) (*httpapi.None, error) {
			var g Gateway
			err := db.WithTenant(ctx, r.Pool, in.SchoolID, db.Actor{RequestID: req.RequestID, Action: "payment.webhook"}, func(tx pgx.Tx) (err error) {
				g, _, err = gatewayOf(ctx, cfg, sqlc.New(tx), in.SchoolID)
				return err
			})
			if err != nil {
				return nil, err
			}
			if g == nil || in.Gateway != g.Name() {
				return nil, huma.Error404NotFound("Unknown gateway.")
			}
			return nil, receive(ctx, r, g, in.SchoolID, req.RequestID, in.header, in.RawBody)
		})

	if cfg.PaymentGateway != "mock" {
		return
	}
	m := mock{cfg.WebOrigin, []byte(cfg.MockGatewayKey)}
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/mock-checkout", Permission: httpapi.Public, Summary: "What the practice payment page shows"},
		func(_ context.Context, _ *httpapi.Request, in *struct {
			Token string `query:"token" required:"true"`
		}) (*httpapi.One[Checkout], error) {
			c, err := m.open(in.Token)
			return &httpapi.One[Checkout]{Body: c}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/mock-checkout", Permission: httpapi.Public, Summary: "Choose how the practice payment ends", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Token   string `json:"token"`
				Outcome string `json:"outcome" enum:"paid,failed,cancelled"`
			}
		}) (*httpapi.None, error) {
			c, err := m.open(in.Body.Token)
			if err != nil {
				return nil, err
			}
			body, err := json.Marshal(Event{ID: uuid.NewString(), AttemptID: c.AttemptID, Amount: c.Amount, Status: in.Body.Outcome, Reference: "MOCK-" + strings.ToUpper(c.AttemptID.String()[:8])})
			if err != nil {
				return nil, err
			}
			return nil, receive(ctx, r, m, c.SchoolID, req.RequestID, http.Header{mockSignature: {m.sign("event", body)}}, body)
		})
}
