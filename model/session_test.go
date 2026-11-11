package model

import (
	"encoding/base64"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestSessionTrimIndexes(t *testing.T) {
	now := time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)
	rows := []*Session{
		{GeneratedTime: now.Add(-5 * time.Hour), ExpiresAt: now.Add(time.Hour)},
		{GeneratedTime: now.Add(-4 * time.Hour), ExpiresAt: now.Add(-time.Minute)},
		{GeneratedTime: now.Add(-3 * time.Hour), ExpiresAt: now.Add(time.Hour)},
		{GeneratedTime: now.Add(-2 * time.Hour), ExpiresAt: now.Add(time.Hour)},
		{GeneratedTime: now.Add(-time.Hour), ExpiresAt: now.Add(time.Hour)},
		{GeneratedTime: now, ExpiresAt: now.Add(time.Hour)},
	}
	got := sessionTrimIndexes(rows, 5, now)
	if len(got) != 1 || got[0] != 0 {
		t.Fatalf("trim at cap: %v", got)
	}
	if sessionTrimIndexes(rows[:4], 5, now) != nil {
		t.Fatal("under the cap should keep every live session")
	}
}

func TestClassifySession(t *testing.T) {
	now := time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)
	sessionId := "user/2026-10-30T12:00:00Z"
	current := hashSession(t, sessionId)
	older := hashSession(t, sessionId)
	row := &Session{Token: current, ExpiresAt: now.Add(time.Hour)}

	if got := classifySession(sessionId, current, row, now); got != SessionCurrent {
		t.Fatalf("current: %v", got)
	}
	if got := classifySession(sessionId, older, row, now); got != SessionStale {
		t.Fatalf("older secret: %v", got)
	}
	if got := classifySession(sessionId, hashSession(t, "other"), row, now); got != SessionDrop {
		t.Fatalf("other secret: %v", got)
	}
	expired := *row
	expired.ExpiresAt = now.Add(-time.Second)
	if got := classifySession(sessionId, current, &expired, now); got != SessionDrop {
		t.Fatalf("expired: %v", got)
	}
	if got := classifySession(sessionId, current, nil, now); got != SessionDrop {
		t.Fatalf("missing: %v", got)
	}
}

func TestEncodedSessionTokenMatches(t *testing.T) {
	const sessionId = "user/2026-10-30T12:00:00Z"
	encoded, err := encodedSessionToken(sessionId)
	if err != nil {
		t.Fatal(err)
	}
	if !sessionSecretMatches(sessionId, encoded) {
		t.Fatal("encoded token did not match the session id")
	}
	if sessionSecretMatches("other", encoded) {
		t.Fatal("encoded token matched a different session id")
	}
}

func TestEncodedSessionTokenLongId(t *testing.T) {
	// 32-char user id + RFC3339 with offset → base64 session id > 72 bytes.
	raw := "fe56f2d9c8ecc57a6cba3ec1bfa0f067/2026-11-11T16:31:57-05:00"
	sessionId := base64.StdEncoding.EncodeToString([]byte(raw))
	if len(sessionId) <= 72 {
		t.Fatalf("fixture too short: %d", len(sessionId))
	}
	encoded, err := encodedSessionToken(sessionId)
	if err != nil {
		t.Fatal(err)
	}
	if !sessionSecretMatches(sessionId, encoded) {
		t.Fatal("long session id token did not match")
	}
}

func hashSession(t *testing.T, sessionId string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword(sessionSecretMaterial(sessionId), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(hash)
}
