package config

import (
	"strings"
	"testing"
)

func TestMockPaymentsNeverRunInProduction(t *testing.T) {
	for _, name := range []string{"DATABASE_URL", "ADDR", "WEB_ORIGIN", "RESEND_API_KEY", "EMAIL_FROM"} {
		t.Setenv(name, "x")
	}
	load := func(env, gateway string) (Config, error) {
		t.Setenv("APP_ENV", env)
		t.Setenv("PAYMENT_GATEWAY", gateway)
		return Load()
	}
	if _, err := load("production", "mock"); err == nil || !strings.Contains(err.Error(), "practice") {
		t.Fatal("production started with the mock gateway:", err)
	}
	if c, err := load("production", ""); err != nil || c.PaymentGateway != "" {
		t.Fatal("production must have no online payments by default:", c.PaymentGateway, err)
	}
	if c, _ := load("", ""); c.PaymentGateway != "mock" {
		t.Fatal("development should use the mock")
	}
	if _, err := load("", "stripe"); err == nil {
		t.Fatal("accepted an unknown gateway")
	}
}
