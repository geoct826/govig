package helper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const smtp2goSendURL = "https://api.smtp2go.com/v3/email/send"

// Default when SMTP2GO_API_KEY_FILE is unset (matches app.yaml / config/prod.env).
const defaultSmtp2goAPIKeyFile = "env/prod/smtp2go_api_key"

var (
	smtp2goKeyMu   sync.Mutex
	smtp2goKey     string
	smtp2goKeyRead bool
)

func smtp2goAPIKeyFile() string {
	if v := strings.TrimSpace(os.Getenv("SMTP2GO_API_KEY_FILE")); v != "" {
		return v
	}
	return defaultSmtp2goAPIKeyFile
}

func loadSmtp2goAPIKey() (string, error) {
	path := smtp2goAPIKeyFile()
	smtp2goKeyMu.Lock()
	defer smtp2goKeyMu.Unlock()
	if smtp2goKeyRead {
		if smtp2goKey == "" {
			return "", fmt.Errorf("smtp2go api key file %q is empty", path)
		}
		return smtp2goKey, nil
	}
	smtp2goKeyRead = true
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read smtp2go api key file %q: %w", path, err)
	}
	smtp2goKey = strings.TrimSpace(string(b))
	if smtp2goKey == "" {
		return "", fmt.Errorf("smtp2go api key file %q is empty", path)
	}
	return smtp2goKey, nil
}

type smtp2goSendBody struct {
	Sender   string   `json:"sender"`
	To       []string `json:"to"`
	Subject  string   `json:"subject"`
	TextBody string   `json:"text_body"`
	HTMLBody string   `json:"html_body,omitempty"`
}

// EmailSender posts HTML and a text alternative. Production uses SMTP2GO;
// tests replace this with a fake (same pattern as gcsAPIBase).
var EmailSender = emailSenderSMTP2GO

// emailSenderSMTP2GO posts to SMTP2GO's /v3/email/send endpoint.
// The API key is read from SMTP2GO_API_KEY_FILE (default env/prod/smtp2go_api_key).
func emailSenderSMTP2GO(toEmail, subject, textBody, htmlBody string) error {
	apiKey, err := loadSmtp2goAPIKey()
	if err != nil {
		return err
	}

	payload := smtp2goSendBody{
		Sender:   "no-reply@gctstudio.com",
		To:       []string{toEmail},
		Subject:  subject,
		TextBody: textBody,
		HTMLBody: htmlBody,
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

	respBody, err := io.ReadAll(resp.Body)
	return smtp2goResult(resp.StatusCode, resp.Status, respBody, err)
}

func smtp2goResult(statusCode int, status string, body []byte, readErr error) error {
	if readErr != nil {
		return fmt.Errorf("read smtp2go response: %w", readErr)
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("smtp2go: status %s: %s", status, strings.TrimSpace(string(body)))
	}
	return nil
}

func LinkMail(base, email, subject, intro, path, token string) error {
	link := token
	if base != "" {
		link = base + path + "#token=" + url.QueryEscape(token)
	}
	return SendRendered(email, subject, intro, link)
}
