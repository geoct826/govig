package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInvalidBearerContinuesWithoutUser(t *testing.T) {
	var called bool
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if got := GetUserId(r.Context()); got != "" {
			t.Errorf("user id %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
	req.Header.Set("Authorization", "Bearer not-a-token")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if !called {
		t.Fatal("request stopped before the handler")
	}
	if rr.Code == http.StatusUnauthorized {
		t.Fatal("invalid bearer returned 401")
	}
}

func TestPublicBaseURLFromEnv(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "https://govig.example/")
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/graphql", nil)
	if got := publicBaseURL(req); got != "https://govig.example" {
		t.Fatalf("public base %q", got)
	}
	if got := PublicBaseURL(); got != "https://govig.example" {
		t.Fatalf("configured base %q", got)
	}
}

func TestCORSPreflightAndRequest(t *testing.T) {
	captureLogs(t)
	t.Setenv("CORS_ORIGINS", "*")
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	pre := httptest.NewRequest(http.MethodOptions, "/graphql", nil)
	preRec := httptest.NewRecorder()
	handler.ServeHTTP(preRec, pre)
	if preRec.Code != http.StatusOK {
		t.Fatalf("preflight status %d", preRec.Code)
	}
	if preRec.Header().Get("Access-Control-Allow-Origin") != "*" ||
		preRec.Header().Get("Access-Control-Allow-Headers") != "Content-Type, Authorization, X-GA-Client-Id, X-Govig-Device-Id" ||
		preRec.Header().Get("Access-Control-Max-Age") != "3600" {
		t.Fatalf("preflight headers: %v", preRec.Header())
	}

	post := httptest.NewRequest(http.MethodPost, "/health", nil)
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, post)
	if postRec.Header().Get("Access-Control-Allow-Origin") != "*" || postRec.Header().Get("Access-Control-Max-Age") != "" {
		t.Fatalf("request headers: %v", postRec.Header())
	}
}

func TestCORSAllowlist(t *testing.T) {
	t.Setenv("CORS_ORIGINS", "https://govig.com, http://localhost:5173")
	if got := corsAllowOrigin("http://localhost:5173"); got != "http://localhost:5173" {
		t.Fatalf("allowed %q", got)
	}
	if got := corsAllowOrigin("https://evil.example"); got != "" {
		t.Fatalf("denied %q", got)
	}
}

func TestGraphQLBodyRestored(t *testing.T) {
	captureLogs(t)
	const body = `{"operationName":"Health","query":"query Health { health { status } }"}`
	var seen string
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		seen = string(b)
		if op, _ := r.Context().Value(operationKey).(string); op != "Health" {
			t.Fatalf("operation %q", op)
		}
	}))
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if seen != body {
		t.Fatalf("body %q", seen)
	}
}
