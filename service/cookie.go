package service

import (
	"context"
	"net/http"
	"time"
)

const RefreshCookieName = "refresh_token"

func refreshCookie(value string, expires time.Time, maxAge int) *http.Cookie {
	cookie := &http.Cookie{
		Name:     RefreshCookieName,
		Value:    value,
		Path:     "/graphql",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	if !expires.IsZero() {
		cookie.Expires = expires
	}
	return cookie
}

func SetRefreshCookie(ctx context.Context, token string, expiresAt time.Time) {
	w := GetResponseWriter(ctx)
	if w == nil || token == "" {
		return
	}
	http.SetCookie(w, refreshCookie(token, expiresAt.UTC(), int(time.Until(expiresAt).Seconds())))
}

func ClearRefreshCookie(ctx context.Context) {
	if w := GetResponseWriter(ctx); w != nil {
		clearRefreshCookie(w)
	}
}

func ClearRefreshCookieWriter(w http.ResponseWriter) {
	clearRefreshCookie(w)
}

func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, refreshCookie("", time.Time{}, -1))
}
