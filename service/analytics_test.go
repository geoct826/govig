package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetGAClientIDFromHeader(t *testing.T) {
	captureLogs(t)
	var got string
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = GetGAClientID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
	req.Header.Set(gaClientIDHeader, "1234567890.0987654321")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if got != "1234567890.0987654321" {
		t.Fatalf("client id %q", got)
	}
}

func TestTrackEventNoopWithoutConfig(t *testing.T) {
	t.Setenv("GA_MEASUREMENT_ID", "")
	resetGAAPISecretForTest()
	var hit bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	defer srv.Close()
	prev := gaCollectURL
	gaCollectURL = srv.URL
	defer func() { gaCollectURL = prev }()

	ctx := context.WithValue(context.Background(), gaClientIDKey, "1.2")
	TrackEvent(ctx, "signup", nil)
	if hit {
		t.Fatal("posted without measurement id")
	}
}

func TestTrackEventNoopWithoutClientID(t *testing.T) {
	t.Setenv("GA_MEASUREMENT_ID", "G-TEST")
	dir := t.TempDir()
	secret := filepath.Join(dir, "ga_api_secret")
	if err := os.WriteFile(secret, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GA_API_SECRET_FILE", secret)
	resetGAAPISecretForTest()

	var hit bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	defer srv.Close()
	prev := gaCollectURL
	gaCollectURL = srv.URL
	defer func() { gaCollectURL = prev }()

	TrackEvent(context.Background(), "signup", nil)
	if hit {
		t.Fatal("posted without client id")
	}
}

func TestTrackEventPosts(t *testing.T) {
	captureLogs(t)
	t.Setenv("GA_MEASUREMENT_ID", "G-TEST")
	dir := t.TempDir()
	secret := filepath.Join(dir, "ga_api_secret")
	if err := os.WriteFile(secret, []byte("sekret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GA_API_SECRET_FILE", secret)
	resetGAAPISecretForTest()

	var method, rawQuery, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		rawQuery = r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	prev := gaCollectURL
	gaCollectURL = srv.URL
	defer func() { gaCollectURL = prev }()

	ctx := context.WithValue(context.Background(), gaClientIDKey, "111.222")
	TrackEvent(ctx, "signup", map[string]any{"method": "email"})
	if method != http.MethodPost {
		t.Fatalf("method %q", method)
	}
	if !strings.Contains(rawQuery, "measurement_id=G-TEST") || !strings.Contains(rawQuery, "api_secret=sekret") {
		t.Fatalf("query %q", rawQuery)
	}
	if !strings.Contains(body, `"client_id":"111.222"`) || !strings.Contains(body, `"name":"signup"`) {
		t.Fatalf("body %q", body)
	}
}
