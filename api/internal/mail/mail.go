// Package mail sends email through Resend, or prints it in development.
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sandilya27/sms/api/internal/config"
)

var client = &http.Client{Timeout: 15 * time.Second}

func Send(ctx context.Context, cfg config.Config, to, subject, text string) error {
	if cfg.ResendKey == "" { // config.Load refuses this in production
		fmt.Printf("\n--- email to %s ---\n%s\n\n%s\n---\n", to, subject, text)
		return nil
	}
	body, _ := json.Marshal(map[string]any{"from": cfg.EmailFrom, "to": []string{to}, "subject": subject, "text": text})
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.ResendKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("email provider returned %s", res.Status)
	}
	return nil
}
