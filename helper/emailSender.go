package helper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const smtp2goSendURL = "https://api.smtp2go.com/v3/email/send"

// Default path for the SMTP2GO API key (single line, no trailing newline required).
// Copy secrets/smtp2go_api_key.example to secrets/smtp2go_api_key and paste your key.
const Smtp2goAPIKeyFile = "secrets/smtp2go_api_key"

var (
	smtp2goKeyMu   sync.Mutex
	smtp2goKey     string
	smtp2goKeyRead bool
)

func loadSmtp2goAPIKey() (string, error) {
	smtp2goKeyMu.Lock()
	defer smtp2goKeyMu.Unlock()
	if smtp2goKeyRead {
		if smtp2goKey == "" {
			return "", fmt.Errorf("smtp2go api key file %q is empty", Smtp2goAPIKeyFile)
		}
		return smtp2goKey, nil
	}
	smtp2goKeyRead = true
	b, err := os.ReadFile(Smtp2goAPIKeyFile)
	if err != nil {
		return "", fmt.Errorf("read smtp2go api key file %q: %w", Smtp2goAPIKeyFile, err)
	}
	smtp2goKey = strings.TrimSpace(string(b))
	if smtp2goKey == "" {
		return "", fmt.Errorf("smtp2go api key file %q is empty", Smtp2goAPIKeyFile)
	}
	return smtp2goKey, nil
}

type smtp2goSendBody struct {
	Sender   string   `json:"sender"`
	To       []string `json:"to"`
	Subject  string   `json:"subject"`
	TextBody string   `json:"text_body"`
}

// EmailSender posts a plain-text email to SMTP2GO's /v3/email/send endpoint.
// toEmail is the recipient; subject and body are the message fields.
// The API key is read from secrets/smtp2go_api_key (see Smtp2goAPIKeyFile).
func EmailSender(toEmail, subject, body string) error {
	apiKey, err := loadSmtp2goAPIKey()
	if err != nil {
		return err
	}

	payload := smtp2goSendBody{
		Sender:   "no-reply@gctstudio.com",
		To:       []string{toEmail},
		Subject:  subject,
		TextBody: body,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal smtp2go body: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, smtp2goSendURL, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("build smtp2go request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Smtp2go-Api-Key", apiKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("smtp2go request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("smtp2go: status %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}
	return nil
}
