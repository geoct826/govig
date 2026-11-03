package service

import (
	"bytes"
	"context"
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

const defaultGAAPISecretFile = "env/prod/ga_api_secret"

// Overridable in tests.
var gaCollectURL = "https://www.google-analytics.com/mp/collect"

var (
	gaSecretMu   sync.Mutex
	gaSecret     string
	gaSecretRead bool
)

func gaAPISecretFile() string {
	if v := strings.TrimSpace(os.Getenv("GA_API_SECRET_FILE")); v != "" {
		return v
	}
	return defaultGAAPISecretFile
}

func loadGAAPISecret() (string, error) {
	path := gaAPISecretFile()
	gaSecretMu.Lock()
	defer gaSecretMu.Unlock()
	if gaSecretRead {
		if gaSecret == "" {
			return "", fmt.Errorf("ga api secret file %q is empty", path)
		}
		return gaSecret, nil
	}
	gaSecretRead = true
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	gaSecret = strings.TrimSpace(string(b))
	if gaSecret == "" {
		return "", fmt.Errorf("ga api secret file %q is empty", path)
	}
	return gaSecret, nil
}

// resetGAAPISecretForTest clears the cached secret (tests only).
func resetGAAPISecretForTest() {
	gaSecretMu.Lock()
	defer gaSecretMu.Unlock()
	gaSecret = ""
	gaSecretRead = false
}

// TrackEvent sends one event via the GA4 Measurement Protocol.
// No-op when measurement id, API secret, or client_id is missing. Failures are logged only.
func TrackEvent(ctx context.Context, name string, params map[string]any) {
	measurementID := strings.TrimSpace(os.Getenv("GA_MEASUREMENT_ID"))
	clientID := GetGAClientID(ctx)
	name = strings.TrimSpace(name)
	if measurementID == "" || clientID == "" || name == "" {
		return
	}
	secret, err := loadGAAPISecret()
	if err != nil {
		c := &ContextDetail{Ctx: ctx, FunctionName: "TrackEvent", TranID: GetTranID(ctx)}
		Event(c, "WARNING", "analytics.secret", err.Error())
		return
	}

	event := map[string]any{"name": name}
	if params != nil {
		event["params"] = params
	}
	body := map[string]any{
		"client_id": clientID,
		"events":    []map[string]any{event},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		c := &ContextDetail{Ctx: ctx, FunctionName: "TrackEvent", TranID: GetTranID(ctx)}
		Event(c, "WARNING", "analytics.encode", err.Error())
		return
	}

	u, err := url.Parse(gaCollectURL)
	if err != nil {
		return
	}
	q := u.Query()
	q.Set("measurement_id", measurementID)
	q.Set("api_secret", secret)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(raw))
	if err != nil {
		c := &ContextDetail{Ctx: ctx, FunctionName: "TrackEvent", TranID: GetTranID(ctx)}
		Event(c, "WARNING", "analytics.request", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		c := &ContextDetail{Ctx: ctx, FunctionName: "TrackEvent", TranID: GetTranID(ctx)}
		Event(c, "WARNING", "analytics.send", err.Error())
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 300 {
		c := &ContextDetail{Ctx: ctx, FunctionName: "TrackEvent", TranID: GetTranID(ctx)}
		Event(c, "WARNING", "analytics.send", fmt.Sprintf("status %s", resp.Status))
	}
}
