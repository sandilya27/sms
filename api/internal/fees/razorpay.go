package fees

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
)

// razorpay takes money into one school's own Razorpay account, through payment links.
// https://razorpay.com/docs/api/payments/payment-links/
type razorpay struct {
	url, origin                  string
	keyID, secret, webhookSecret string
}

func loadRazorpay(ctx context.Context, cfg config.Config, q *sqlc.Queries, school uuid.UUID) (razorpay, bool, error) {
	a, err := q.GetPaymentAccount(ctx, school)
	if err != nil {
		return razorpay{}, false, err
	}
	g := razorpay{url: cfg.RazorpayURL, origin: cfg.WebOrigin, keyID: a.KeyID}
	if g.secret, err = unseal(cfg.SecretsKey, school, a.KeySecret); err != nil {
		return g, false, err
	}
	g.webhookSecret, err = unseal(cfg.SecretsKey, school, a.WebhookSecret)
	return g, a.Enabled, err
}

func sealer(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// seal encrypts a school's secret. It can only be opened again for the same school.
func seal(key []byte, school uuid.UUID, secret string) ([]byte, error) {
	s, err := sealer(key)
	if err != nil {
		return nil, err
	}
	return s.Seal(nil, nil, []byte(secret), school[:]), nil
}

func unseal(key []byte, school uuid.UUID, sealed []byte) (string, error) {
	s, err := sealer(key)
	if err != nil {
		return "", err
	}
	secret, err := s.Open(nil, nil, sealed, school[:])
	if err != nil {
		return "", errors.New("a school's gateway keys can't be decrypted: SECRETS_KEY has changed")
	}
	return string(secret), nil
}

func (razorpay) Name() string { return "razorpay" }

type paymentLink struct {
	ID          string `json:"id"`
	ShortURL    string `json:"short_url"`
	Status      string `json:"status"`
	ReferenceID string `json:"reference_id"`
	AmountPaid  int64  `json:"amount_paid"`
	Amount      int64  `json:"amount"`
	Payments    []struct {
		ID string `json:"payment_id"`
	} `json:"payments"`
}

var client = &http.Client{Timeout: 10 * time.Second}

var errKeys = errors.New("razorpay refused the keys")

func (g razorpay) call(ctx context.Context, method, path string, body, out any) error {
	var data []byte
	if body != nil {
		var err error
		if data, err = json.Marshal(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, g.url+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.SetBasicAuth(g.keyID, g.secret)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode == http.StatusUnauthorized {
		return errKeys
	}
	if res.StatusCode/100 != 2 {
		var problem struct{ Error struct{ Description string } }
		_ = json.Unmarshal(raw, &problem) // the status says enough without it
		return fmt.Errorf("razorpay answered %d: %s", res.StatusCode, problem.Error.Description)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// Razorpay needs a link to live at least 15 minutes. A short life keeps an old tab from paying a bill settled since.
const linkLife = 30 * time.Minute

func (g razorpay) CreateCheckout(ctx context.Context, c Checkout) (Page, error) {
	expires := time.Now().Add(linkLife)
	var link paymentLink
	// Nothing about the student or family is sent. The title is the fee's name.
	err := g.call(ctx, "POST", "/payment_links/", map[string]any{
		"amount": c.Amount, "currency": "INR", "accept_partial": false,
		"reference_id": c.AttemptID.String(), "description": c.Title, "expire_by": expires.Unix(),
		"notify": map[string]bool{"sms": false, "email": false}, "reminder_enable": false,
		"callback_url": g.origin + "/invoices/" + c.InvoiceID.String() + "?payment=returned", "callback_method": "get",
	}, &link)
	if err == nil && (link.ID == "" || link.ShortURL == "") {
		err = errors.New("razorpay's answer had no link")
	}
	return Page{ID: link.ID, URL: link.ShortURL, Expires: &expires}, err
}

// event says how a link ended, or errNotOurs if it hasn't.
func (l paymentLink) event(id, payment string) (Event, error) {
	attempt, err := uuid.Parse(l.ReferenceID)
	if err != nil {
		return Event{}, errNotOurs // the school also uses payment links of its own
	}
	switch l.Status {
	case "paid":
		return Event{ID: id, AttemptID: attempt, Amount: l.AmountPaid, Status: "paid", Reference: payment}, nil
	case "expired", "cancelled":
		return Event{ID: id, AttemptID: attempt, Amount: l.Amount, Status: "cancelled"}, nil
	}
	return Event{}, errNotOurs
}

func (g razorpay) ParseWebhook(header http.Header, body []byte) (Event, error) {
	h := hmac.New(sha256.New, []byte(g.webhookSecret))
	h.Write(body)
	if !hmac.Equal([]byte(header.Get("X-Razorpay-Signature")), []byte(hex.EncodeToString(h.Sum(nil)))) {
		return Event{}, errors.New("wrong signature")
	}
	var m struct {
		Event   string
		Payload struct {
			PaymentLink struct{ Entity paymentLink } `json:"payment_link"`
			Payment     struct{ Entity struct{ ID string } }
		}
	}
	if err := json.Unmarshal(body, &m); err != nil {
		return Event{}, err
	}
	if !strings.HasPrefix(m.Event, "payment_link.") {
		return Event{}, errNotOurs
	}
	return m.Payload.PaymentLink.Entity.event(header.Get("X-Razorpay-Event-Id"), m.Payload.Payment.Entity.ID)
}

// CheckOpenPayments asks Razorpay about payments it hasn't told us the end of. A family's money
// must be recorded even if the school typed the webhook wrongly, or our server was down for a day.
func CheckOpenPayments(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	if cfg.PaymentGateway != "razorpay" {
		return nil
	}
	waiting, err := sqlc.New(pool).OpenPayments(ctx)
	if err != nil {
		return err
	}
	for _, w := range waiting {
		if err := checkPayment(ctx, pool, cfg, w); err != nil && ctx.Err() == nil {
			slog.Error("open payment not checked", "school", w.SchoolID, "attempt", w.AttemptID, "error", err) // the others still matter
		}
	}
	return ctx.Err()
}

func checkPayment(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, w sqlc.OpenPaymentsRow) error {
	actor := db.Actor{Action: "payment.checked"}
	var g razorpay
	err := db.WithTenant(ctx, pool, w.SchoolID, actor, func(tx pgx.Tx) (err error) {
		g, _, err = loadRazorpay(ctx, cfg, sqlc.New(tx), w.SchoolID)
		return err
	})
	if err != nil {
		return err
	}
	var link paymentLink
	if err := g.call(ctx, "GET", "/payment_links/"+url.PathEscape(w.GatewayID), nil, &link); err != nil {
		return err
	}
	payment := ""
	if len(link.Payments) > 0 {
		payment = link.Payments[0].ID
	}
	e, err := link.event("check:"+link.ID+":"+link.Status, payment)
	if errors.Is(err, errNotOurs) {
		return nil // still open
	}
	return record(ctx, pool, g, w.SchoolID, actor, e)
}

type PaymentAccount struct {
	Gateway   string `json:"gateway" enum:"razorpay,mock,none" doc:"What this server uses for online payments"`
	Connected bool   `json:"connected"`
	Enabled   bool   `json:"enabled" doc:"Families can pay online"`
	KeyID     string `json:"keyId"`
	Webhook   string `json:"webhook" doc:"The address to give the gateway"`
}

func accountRoutes(r httpapi.Router, cfg config.Config) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/payment-account", Permission: "school:manage", Summary: "How the school takes money online. Its secrets are never shown"},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.One[PaymentAccount], error) {
			out := PaymentAccount{Gateway: "none"}
			if cfg.PaymentGateway != "" {
				out.Gateway = cfg.PaymentGateway
			}
			if cfg.PaymentGateway != "razorpay" {
				return &httpapi.One[PaymentAccount]{Body: out}, nil
			}
			out.Webhook = cfg.WebOrigin + "/api/v1/payment-events/razorpay/" + req.School.String()
			a, err := sqlc.New(req.Tx).GetPaymentAccount(ctx, req.School)
			if errors.Is(err, pgx.ErrNoRows) {
				return &httpapi.One[PaymentAccount]{Body: out}, nil
			}
			out.Connected, out.Enabled, out.KeyID = true, a.Enabled, a.KeyID
			return &httpapi.One[PaymentAccount]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/payment-account", Permission: "school:manage", Summary: "Connect the school's own Razorpay account, once Razorpay accepts its keys", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				KeyID         string `json:"keyId" maxLength:"60" pattern:"^rzp_(test|live)_[A-Za-z0-9]+$" patternDescription:"a Razorpay key ID, which starts with rzp_live_ or rzp_test_"`
				KeySecret     string `json:"keySecret" minLength:"8" maxLength:"100"`
				WebhookSecret string `json:"webhookSecret" minLength:"16" maxLength:"100"`
			}
		}) (*httpapi.None, error) {
			b := in.Body
			if cfg.PaymentGateway != "razorpay" {
				return nil, huma.Error409Conflict("Razorpay is not switched on for this server.")
			}
			// Test keys say money arrived when none did, like the mock.
			if cfg.Production && !strings.HasPrefix(b.KeyID, "rzp_live_") {
				return nil, httpapi.Invalid(map[string]string{"keyId": "is a test key, so no real money would arrive. Use a live key"})
			}
			switch err := (razorpay{url: cfg.RazorpayURL, keyID: b.KeyID, secret: b.KeySecret}).call(ctx, "GET", "/payment_links?count=1", nil, nil); {
			case errors.Is(err, errKeys):
				return nil, httpapi.Invalid(map[string]string{"keySecret": "doesn't go with this key ID, Razorpay says"})
			case err != nil:
				slog.Warn("razorpay keys not checked", "school", req.School, "error", err)
				return nil, huma.Error502BadGateway("Razorpay could not check these keys just now. Nothing was saved. Try again in a few minutes.")
			}
			secret, err := seal(cfg.SecretsKey, req.School, b.KeySecret)
			if err != nil {
				return nil, err
			}
			webhook, err := seal(cfg.SecretsKey, req.School, b.WebhookSecret)
			if err != nil {
				return nil, err
			}
			return nil, sqlc.New(req.Tx).SavePaymentAccount(ctx, sqlc.SavePaymentAccountParams{SchoolID: req.School, KeyID: b.KeyID, KeySecret: secret, WebhookSecret: webhook})
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/payment-account/enabled", Permission: "school:manage", Summary: "Stop or start taking money online. Payments already begun still count", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Enabled bool `json:"enabled"`
			}
		}) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).EnablePaymentAccount(ctx, sqlc.EnablePaymentAccountParams{SchoolID: req.School, Enabled: in.Body.Enabled}))
		})
}
