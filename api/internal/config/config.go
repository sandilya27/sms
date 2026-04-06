// Package config reads settings from the environment. Development has working
// defaults; production refuses to start until every setting is given.
package config

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Production  bool
	DatabaseURL string // the restricted `app` role
	OwnerURL    string // owns the tables; migrations and setup commands only
	Addr        string
	WebOrigin   string
	TrustProxy  bool // read the client IP from X-Forwarded-For
	ResendKey   string
	EmailFrom   string

	PaymentGateway string // "razorpay", "mock", or empty for no online payments
	MockGatewayKey string
	RazorpayURL    string
	SecretsKey     []byte // encrypts the gateway keys that schools give us; 32 bytes
}

func Load() (Config, error) {
	c := Config{Production: os.Getenv("APP_ENV") == "production"}
	var missing []string
	get := func(name, dev string) string {
		if v := os.Getenv(name); v != "" {
			return v
		}
		if c.Production {
			missing = append(missing, name)
		}
		return dev
	}
	c.DatabaseURL = get("DATABASE_URL", "postgres://app:dev-app@127.0.0.1:5440/sms")
	c.OwnerURL = os.Getenv("DATABASE_OWNER_URL") // checked by the commands that need it
	if c.OwnerURL == "" && !c.Production {
		c.OwnerURL = "postgres://app_owner:dev-owner@127.0.0.1:5440/sms"
	}
	c.Addr = get("ADDR", "127.0.0.1:8080")
	c.WebOrigin = strings.TrimSuffix(get("WEB_ORIGIN", "http://localhost:3000"), "/")
	c.TrustProxy = os.Getenv("TRUST_PROXY") == "true"
	c.ResendKey = get("RESEND_API_KEY", "")
	c.EmailFrom = get("EMAIL_FROM", "School ERP <no-reply@localhost>")
	// The mock says money arrived when none did, so it must never run where money is real.
	if c.PaymentGateway = os.Getenv("PAYMENT_GATEWAY"); c.PaymentGateway == "" && !c.Production {
		c.PaymentGateway = "mock"
	}
	c.MockGatewayKey = "dev-mock-gateway"
	switch {
	case c.PaymentGateway == "mock" && c.Production:
		return c, errors.New("PAYMENT_GATEWAY=mock is for practice and can't be used in production")
	case c.PaymentGateway != "mock" && c.PaymentGateway != "razorpay" && c.PaymentGateway != "":
		return c, fmt.Errorf("unknown PAYMENT_GATEWAY %q", c.PaymentGateway)
	}
	c.RazorpayURL = "https://api.razorpay.com/v1"
	if v := os.Getenv("SECRETS_KEY"); v != "" {
		key, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(key) != 32 {
			return c, errors.New("SECRETS_KEY must be 32 random bytes in base64")
		}
		c.SecretsKey = key
	} else if !c.Production {
		key := sha256.Sum256([]byte("dev-secrets"))
		c.SecretsKey = key[:]
	} else if c.PaymentGateway == "razorpay" {
		missing = append(missing, "SECRETS_KEY")
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("missing settings: %s", strings.Join(missing, ", "))
	}
	return c, nil
}
