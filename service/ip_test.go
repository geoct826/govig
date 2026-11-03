package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIPUsesAppEngineHeader(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/graphql", nil)
	r.Header.Set("X-Appengine-User-IP", "203.0.113.5")
	r.RemoteAddr = "10.0.0.1:1234"

	if got := clientIP(r); got != "203.0.113.5" {
		t.Fatalf("client IP: %s", got)
	}
}

func TestClientIPFallsBackToRemoteAddr(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/graphql", nil)
	r.RemoteAddr = "10.0.0.8:4321"

	if got := clientIP(r); got != "10.0.0.8" {
		t.Fatalf("client IP: %s", got)
	}
}
