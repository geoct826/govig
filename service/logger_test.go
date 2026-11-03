package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := logOut
	logOut = buf
	t.Cleanup(func() { logOut = prev })
	return buf
}

func decodeLogs(t *testing.T, raw string) []entry {
	t.Helper()
	var out []entry
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "{") {
			t.Fatalf("log line is not a JSON object: %s", line)
		}
		var e entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("log line: %v", err)
		}
		out = append(out, e)
	}
	return out
}

func findEvent(t *testing.T, logs []entry, event string) entry {
	t.Helper()
	for _, e := range logs {
		if e.Event == event {
			return e
		}
	}
	t.Fatalf("missing event %s", event)
	return entry{}
}

func TestLoggerKeys(t *testing.T) {
	buf := captureLogs(t)
	ctx := context.WithValue(context.Background(), UserIdKey, "user-1")
	ctx = context.WithValue(ctx, UserIPKey, "203.0.113.8")
	c := &ContextDetail{Ctx: ctx, FunctionName: "Health", TranID: "tran-9"}
	Logger(c, "entered")
	Event(c, "ERROR", "app.error", "datastore down")
	Event(c, "nope", "custom.event", "hello")
	Event(nil, "WARNING", "jwt.keys", "failed to initialize JWT keys: missing")

	logs := decodeLogs(t, buf.String())
	if len(logs) != 4 {
		t.Fatalf("lines: %d", len(logs))
	}
	got := logs[0]
	if got.Severity != "INFO" || got.Event != "app" || got.Message != "entered" || got.TranID != "tran-9" || got.Function != "Health" || got.UserID != "user-1" || got.ClientIP != "203.0.113.8" {
		t.Fatalf("info line: %+v", got)
	}
	if got.Labels["component"] != "govig" || got.Labels["event"] != "app" || got.Timestamp == "" {
		t.Fatalf("labels: %+v", got.Labels)
	}
	if logs[1].Severity != "ERROR" || logs[1].Event != "app.error" || logs[1].Message != "datastore down" {
		t.Fatalf("error line: %+v", logs[1])
	}
	if logs[2].Severity != "INFO" || logs[2].Event != "custom.event" {
		t.Fatalf("severity: %+v", logs[2])
	}
	if logs[3].Severity != "WARNING" || logs[3].Event != "jwt.keys" || logs[3].TranID != "" {
		t.Fatalf("startup: %+v", logs[3])
	}
}

func TestRequestLogForExplorer(t *testing.T) {
	buf := captureLogs(t)
	t.Setenv("GOOGLE_CLOUD_PROJECT", "govig-test")

	const password = "s3cret-password"
	const querySecret = "reset-secret"
	body := `{"operationName":"SessionLogin(password:\"` + password + `\")","query":"mutation SessionLogin($input: SessionInput!) { sessionLogin(input: $input) { userId } }","variables":{"input":{"password":"` + password + `"}}}`
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		NoteUser(r.Context(), "user-7")
		NoteSession(r.Context(), "session-7")
		w.Write([]byte(`{"errors":[{"message":"email/password not found"}]}`))
	}))
	req := httptest.NewRequest(http.MethodPost, "/graphql?"+querySecret+"=1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "TestAgent")
	req.Header.Set("X-Appengine-User-IP", "203.0.113.5")
	req.Header.Set("X-Cloud-Trace-Context", "abcdef0123456789abcdef0123456789/123;o=1")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	raw := buf.String()
	if strings.Contains(raw, password) || strings.Contains(raw, querySecret) {
		t.Fatalf("secret in log: %s", raw)
	}
	logs := decodeLogs(t, raw)
	if len(logs) != 1 {
		t.Fatalf("lines: %d %s", len(logs), raw)
	}
	got := logs[0]
	if got.Event != "http.request" || got.Severity != "WARNING" || !got.GraphQLError {
		t.Fatalf("request: %+v", got)
	}
	if got.Operation != "SessionLogin" || got.UserID != "user-7" || got.SessionID != "session-7" || got.Auth != "anonymous" || got.ClientIP != "203.0.113.5" {
		t.Fatalf("identity: %+v", got)
	}
	if got.Method != "POST" || got.Path != "/graphql" || got.Status != http.StatusOK || got.TranID == "" {
		t.Fatalf("http fields: %+v", got)
	}
	if got.Labels["component"] != "govig" || got.Labels["event"] != "http.request" || got.Labels["operation"] != "SessionLogin" || got.Labels["auth"] != "anonymous" {
		t.Fatalf("labels: %+v", got.Labels)
	}
	if len(got.ErrorMessages) != 1 || got.ErrorMessages[0] != "email/password not found" {
		t.Fatalf("errors: %+v", got.ErrorMessages)
	}
	if got.TraceID != "abcdef0123456789abcdef0123456789" || got.Trace != "projects/govig-test/traces/abcdef0123456789abcdef0123456789" || got.SpanID != "000000000000007b" || got.Sampled == nil || !*got.Sampled {
		t.Fatalf("trace: %+v", got)
	}
	if got.HTTPRequest == nil || got.HTTPRequest.RequestMethod != "POST" || got.HTTPRequest.RequestURL != "http://example.com/graphql" || got.HTTPRequest.Status != 200 || got.HTTPRequest.RemoteIP != "203.0.113.5" || got.HTTPRequest.UserAgent != "TestAgent" || !strings.HasSuffix(got.HTTPRequest.Latency, "s") {
		t.Fatalf("httpRequest: %+v", got.HTTPRequest)
	}
}

func TestInvalidBearerIsKeyed(t *testing.T) {
	buf := captureLogs(t)
	const token = "not-a-token"
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if GetUserId(r.Context()) != "" {
			t.Fatal("user id set")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-AppEngine-QueueName", "default")
	req.RemoteAddr = "198.51.100.4:443"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	raw := buf.String()
	if strings.Contains(raw, token) || strings.Contains(raw, "Bearer") {
		t.Fatalf("credential in log: %s", raw)
	}
	logs := decodeLogs(t, raw)
	invalid := findEvent(t, logs, "auth.invalid")
	reqLog := findEvent(t, logs, "http.request")
	if invalid.Severity != "WARNING" || !strings.HasPrefix(invalid.Message, "invalid token") || invalid.TranID == "" || invalid.TranID != reqLog.TranID {
		t.Fatalf("invalid: %+v request: %+v", invalid, reqLog)
	}
	if reqLog.Auth != "invalid" || reqLog.Severity != "WARNING" || reqLog.Status != http.StatusNoContent || reqLog.Queue != "default" || reqLog.Labels["queue"] != "default" || reqLog.ClientIP != "198.51.100.4" {
		t.Fatalf("request: %+v", reqLog)
	}
}
