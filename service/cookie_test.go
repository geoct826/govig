package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSetRefreshCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	ctx := context.WithValue(context.Background(), ResponseWriterKey, rec)
	expires := time.Now().Add(2 * time.Hour)

	SetRefreshCookie(ctx, "header.payload.sig", expires)

	raw := rec.Header().Get("Set-Cookie")
	if !strings.Contains(raw, "refresh_token=header.payload.sig") ||
		!strings.Contains(raw, "HttpOnly") ||
		!strings.Contains(raw, "Secure") ||
		!strings.Contains(raw, "SameSite=Strict") ||
		!strings.Contains(raw, "Path=/graphql") {
		t.Fatalf("Set-Cookie: %s", raw)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookie count: %d", len(cookies))
	}
	cookie := cookies[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie flags: httponly=%v secure=%v samesite=%v", cookie.HttpOnly, cookie.Secure, cookie.SameSite)
	}
}

func TestClearRefreshCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	ctx := context.WithValue(context.Background(), ResponseWriterKey, rec)

	ClearRefreshCookie(ctx)

	raw := rec.Header().Get("Set-Cookie")
	if !strings.Contains(raw, "refresh_token=") ||
		!strings.Contains(raw, "Max-Age=0") ||
		!strings.Contains(raw, "HttpOnly") ||
		!strings.Contains(raw, "Path=/graphql") {
		t.Fatalf("Set-Cookie: %s", raw)
	}
}
