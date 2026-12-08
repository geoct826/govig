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

const (
	birdSendPathUS = "https://us1.platform.bird.com/v1/email/messages"
	birdSendPathEU = "https://eu1.platform.bird.com/v1/email/messages"
	// Default when BIRD_API_KEY_FILE is unset (matches app.yaml / config/prod.env).
	defaultBirdAPIKeyFile = "env/prod/bird_api_key"
	defaultMailFrom       = "no-reply@gctstudio.com"
)

func mailFrom() string {
	if v := strings.TrimSpace(os.Getenv("MAIL_FROM")); v != "" {
		return v
	}
	return defaultMailFrom
}

var (
	birdKeyMu   sync.Mutex
	birdKey     string
	birdKeyRead bool
)

func birdAPIKeyFile() string {
	if v := strings.TrimSpace(os.Getenv("BIRD_API_KEY_FILE")); v != "" {
		return v
	}
	return defaultBirdAPIKeyFile
}

func loadBirdAPIKey() (string, error) {
	path := birdAPIKeyFile()
	birdKeyMu.Lock()
	defer birdKeyMu.Unlock()
	if birdKeyRead {
		if birdKey == "" {
			return "", fmt.Errorf("bird api key file %q is empty", path)
		}
		return birdKey, nil
	}
	birdKeyRead = true
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read bird api key file %q: %w", path, err)
	}
	birdKey = strings.TrimSpace(string(b))
	if birdKey == "" {
		return "", fmt.Errorf("bird api key file %q is empty", path)
	}
	return birdKey, nil
}

func birdSendURL(apiKey string) string {
	if strings.HasPrefix(apiKey, "bk_eu1_") {
		return birdSendPathEU
	}
	return birdSendPathUS
}

type birdSendBody struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text,omitempty"`
	HTML    string   `json:"html,omitempty"`
}

// EmailSender posts HTML and a text alternative. Production uses Bird;
// tests replace this with a fake (same pattern as gcsAPIBase).
var EmailSender = emailSenderBird

// emailSenderBird posts to Bird's /v1/email/messages endpoint.
// The API key is read from BIRD_API_KEY_FILE (default env/prod/bird_api_key).
func emailSenderBird(toEmail, subject, textBody, htmlBody string) error {
	apiKey, err := loadBirdAPIKey()
	if err != nil {
		return err
	}

	payload := birdSendBody{
		From:    mailFrom(),
		To:      []string{toEmail},
		Subject: subject,
		Text:    textBody,
		HTML:    htmlBody,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal bird body: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, birdSendURL(apiKey), bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("build bird request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("bird request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	return birdResult(resp.StatusCode, resp.Status, respBody, err)
}

func birdResult(statusCode int, status string, body []byte, readErr error) error {
	if readErr != nil {
		return fmt.Errorf("read bird response: %w", readErr)
	}
	// Bird accepts sends with 202 Accepted.
	if statusCode != http.StatusAccepted {
		return fmt.Errorf("bird: status %s: %s", status, strings.TrimSpace(string(body)))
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
