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

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/config"
	"github.com/sandilya27/sms/api/internal/db"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

// Checkout is what a gateway is asked to collect. It must send the school and attempt back in its webhook.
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
	SchoolID  uuid.UUID `json:"schoolId"`
	AttemptID uuid.UUID `json:"attemptId"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"` // paid, failed or cancelled
	Reference string    `json:"reference"`
}

// Gateway is all a real payment provider has to do.
type Gateway interface {
	Name() string
	// CreateCheckout returns the address of the page where the family pays.
	CreateCheckout(ctx context.Context, c Checkout) (string, error)
	// ParseWebhook must check the signature, and fail unless it is right.
	ParseWebhook(header http.Header, body []byte) (Event, error)
}

// mock stands in for a gateway. config refuses to use it in production.
type mock struct {
	origin string
	key    []byte
}

func gateway(cfg config.Config) Gateway {
	if cfg.PaymentGateway == "mock" {
		return mock{cfg.WebOrigin, []byte(cfg.MockGatewayKey)}
	}
	return nil
}

func (m mock) Name() string { return "mock" }

// sign keeps page addresses and webhooks apart, so one can't be passed off as the other.
func (m mock) sign(kind string, data []byte) string {
	h := hmac.New(sha256.New, m.key)
	h.Write([]byte(kind + ":"))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func (m mock) CreateCheckout(_ context.Context, c Checkout) (string, error) {
	data, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return m.origin + "/mock-checkout?token=" + url.QueryEscape(base64.RawURLEncoding.EncodeToString(data)+"."+m.sign("checkout", data)), nil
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
	Gateway string `path:"gateway" maxLength:"30"`
	RawBody []byte
	header  http.Header
}

func (w *Webhook) Resolve(ctx huma.Context) []error {
	w.header = http.Header{}
	ctx.EachHeader(func(name, value string) { w.header.Add(name, value) })
	return nil
}

var _ huma.Resolver = (*Webhook)(nil)

// receive is the only way an online payment is recorded.
func receive(ctx context.Context, r httpapi.Router, g Gateway, requestID string, header http.Header, body []byte) error {
	e, err := g.ParseWebhook(header, body)
	if err != nil {
		slog.Warn("payment webhook refused", "gateway", g.Name(), "request_id", requestID, "error", err)
		return huma.Error401Unauthorized("The signature is wrong.")
	}
	if e.ID == "" || e.Status != "paid" && e.Status != "failed" && e.Status != "cancelled" {
		return huma.Error422UnprocessableEntity("Unknown event.")
	}
	return db.WithTenant(ctx, r.Pool, e.SchoolID, db.Actor{RequestID: requestID, Action: "payment.webhook"}, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		a, err := q.LockAttempt(ctx, e.AttemptID)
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
		if n, err := q.SaveEvent(ctx, sqlc.SaveEventParams{SchoolID: e.SchoolID, Provider: g.Name(), EventID: e.ID, AttemptID: a.ID, Status: e.Status}); err != nil || n == 0 {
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
			if _, err := Pay(ctx, tx, e.SchoolID, Payment{InvoiceID: a.InvoiceID, RequestID: a.ID, Amount: a.Amount, Method: "online", Reference: e.Reference, ReceivedOn: people.Today()}); err != nil {
				return err
			}
		}
		return q.SetAttempt(ctx, sqlc.SetAttemptParams{ID: a.ID, Status: e.Status})
	})
}

func gatewayRoutes(r httpapi.Router, g Gateway) {
	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/invoices/{id}/checkout", Permission: "fees:pay", Summary: "Start paying an invoice's full balance online"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[CheckoutPage], error) {
			if g == nil {
				return nil, huma.Error409Conflict("This school doesn't take online payments yet.")
			}
			q := sqlc.New(req.Tx)
			i, err := lockInvoice(ctx, q, in.ID, int32(req.Scope))
			if err != nil {
				return nil, err
			}
			if i.Balance <= 0 {
				return nil, huma.Error409Conflict("There is nothing left to pay on this invoice.")
			}
			id, err := q.CreateAttempt(ctx, sqlc.CreateAttemptParams{SchoolID: req.School, InvoiceID: i.ID, Amount: i.Balance, Provider: g.Name()})
			if err != nil {
				return nil, err
			}
			// shortcut: a real gateway would be called while the invoice is locked; move the call after the commit when one is added.
			page, err := g.CreateCheckout(ctx, Checkout{SchoolID: req.School, AttemptID: id, InvoiceID: i.ID, Amount: i.Balance, Title: i.Title})
			return &httpapi.One[CheckoutPage]{Body: CheckoutPage{URL: page}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/payment-events/{gateway}", Permission: httpapi.Public, Summary: "Signed messages from the payment gateway", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *Webhook) (*httpapi.None, error) {
			if g == nil || in.Gateway != g.Name() {
				return nil, huma.Error404NotFound("Unknown gateway.")
			}
			return nil, receive(ctx, r, g, req.RequestID, in.header, in.RawBody)
		})

	m, ok := g.(mock)
	if !ok {
		return
	}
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
			body, err := json.Marshal(Event{ID: uuid.NewString(), SchoolID: c.SchoolID, AttemptID: c.AttemptID, Amount: c.Amount, Status: in.Body.Outcome, Reference: "MOCK-" + strings.ToUpper(c.AttemptID.String()[:8])})
			if err != nil {
				return nil, err
			}
			return nil, receive(ctx, r, m, req.RequestID, http.Header{mockSignature: {m.sign("event", body)}}, body)
		})
}
