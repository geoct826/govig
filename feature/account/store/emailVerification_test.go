package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/geoct826/govig/model"
)

func TestVerificationTTL(t *testing.T) {
	register, err := ttlFor(PurposeRegister)
	if err != nil || register != 24*time.Hour {
		t.Fatalf("register ttl: %v %v", register, err)
	}
	invite, err := ttlFor(PurposeInvite)
	if err != nil || invite != 7*24*time.Hour {
		t.Fatalf("invite ttl: %v %v", invite, err)
	}
	reset, err := ttlFor(PurposeReset)
	if err != nil || reset != 30*time.Minute {
		t.Fatalf("reset ttl: %v %v", reset, err)
	}
	otp, err := ttlFor(PurposeOTP)
	if err != nil || otp != 15*time.Minute {
		t.Fatalf("otp ttl: %v %v", otp, err)
	}
	signup, err := ttlFor(PurposeSignup)
	if err != nil || signup != 30*time.Minute {
		t.Fatalf("signup ttl: %v %v", signup, err)
	}
}

func TestParseTokenRoundTrip(t *testing.T) {
	id, err := model.RandomID()
	if err != nil {
		t.Fatal(err)
	}
	secret := bytes.Repeat([]byte{7}, 32)
	token := id + "." + base64.RawURLEncoding.EncodeToString(secret)
	gotID, gotSecret, err := parseToken(token)
	if err != nil || gotID != id || !bytes.Equal(gotSecret, secret) {
		t.Fatalf("parse: id=%s err=%v", gotID, err)
	}
	if _, _, err := parseToken("nope"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("garbage: %v", err)
	}
}

func TestVerificationCurrent(t *testing.T) {
	now := time.Now()
	live := &EmailVerification{Purpose: PurposeRegister, ExpiresAt: now.Add(time.Minute)}
	expired := &EmailVerification{Purpose: PurposeRegister, ExpiresAt: now.Add(-time.Second)}
	if !verificationCurrent(live, PurposeRegister, now) {
		t.Fatal("live register row should count")
	}
	if verificationCurrent(expired, PurposeRegister, now) {
		t.Fatal("expired register row should not count")
	}
	if verificationCurrent(live, PurposeInvite, now) {
		t.Fatal("register row should not count as an invite")
	}
}

func TestVerificationUsable(t *testing.T) {
	secret := bytes.Repeat([]byte{9}, 32)
	sum := sha256.Sum256(secret)
	now := time.Now()
	row := &EmailVerification{
		TokenHash: hex.EncodeToString(sum[:]),
		Purpose:   PurposeRegister,
		ExpiresAt: now.Add(time.Hour),
	}
	if !verificationUsable(row, PurposeRegister, secret, now) {
		t.Fatal("live token should be usable")
	}
	if verificationUsable(row, PurposeRegister, bytes.Repeat([]byte{1}, 32), now) || row.Attempts != 0 {
		t.Fatal("wrong secret should stay unused and uncounted")
	}
	expired := *row
	expired.ExpiresAt = now.Add(-time.Second)
	if verificationUsable(&expired, PurposeRegister, secret, now) {
		t.Fatal("expired token should not be usable")
	}
	if verificationUsable(row, PurposeInvite, secret, now) {
		t.Fatal("register token should not be usable as an invite")
	}
	spent := *row
	spent.Attempts = maxVerificationAttempts
	if verificationUsable(&spent, PurposeRegister, secret, now) {
		t.Fatal("attempt cap should not be usable")
	}
}

func TestVerificationAttempts(t *testing.T) {
	secret := bytes.Repeat([]byte{9}, 32)
	sum := sha256.Sum256(secret)
	row := &EmailVerification{
		TokenHash: hex.EncodeToString(sum[:]),
		PersonId:  "person",
		Purpose:   PurposeRegister,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	now := time.Now()

	personId, action, err := evaluateVerification(row, PurposeRegister, secret, now)
	if err != nil || action != "ok" || personId != "person" {
		t.Fatalf("accept: %s %s %v", personId, action, err)
	}

	row.Attempts = 4
	_, action, err = evaluateVerification(row, PurposeRegister, []byte("wrong-secret-wrong-secret-wrong"), now)
	if !errors.Is(err, ErrInvalidToken) || action != "delete" || row.Attempts != 5 {
		t.Fatalf("fifth failure: action=%s attempts=%d err=%v", action, row.Attempts, err)
	}

	row.Attempts = 0
	row.ExpiresAt = now.Add(-time.Second)
	_, action, err = evaluateVerification(row, PurposeRegister, secret, now)
	if !errors.Is(err, ErrInvalidToken) || action != "delete" || row.Attempts != 0 {
		t.Fatalf("expired: action=%s attempts=%d err=%v", action, row.Attempts, err)
	}
}

func TestLivePendingToken(t *testing.T) {
	now := time.Now()
	live := &EmailVerification{Purpose: PurposeReset, ExpiresAt: now.Add(time.Minute), PendingToken: "raw", TaskName: "forgetPassword-1-1"}
	other := &EmailVerification{Purpose: PurposeReset, ExpiresAt: now.Add(time.Minute), PendingToken: "other", TaskName: "forgetPassword-2-2"}
	sent := &EmailVerification{Purpose: PurposeReset, ExpiresAt: now.Add(time.Minute), TaskName: "forgetPassword-1-1"}
	expired := &EmailVerification{Purpose: PurposeReset, ExpiresAt: now.Add(-time.Second), PendingToken: "old", TaskName: "forgetPassword-1-1"}
	register := &EmailVerification{Purpose: PurposeRegister, ExpiresAt: now.Add(time.Minute), PendingToken: "reg", TaskName: "forgetPassword-1-1"}
	if got := LivePendingToken([]*EmailVerification{sent, other, live}, PurposeReset, "forgetPassword-1-1", now); got != "raw" {
		t.Fatalf("live pending: %q", got)
	}
	if got := LivePendingToken([]*EmailVerification{sent}, PurposeReset, "forgetPassword-1-1", now); got != "" {
		t.Fatalf("sent row: %q", got)
	}
	if got := LivePendingToken([]*EmailVerification{expired}, PurposeReset, "forgetPassword-1-1", now); got != "" {
		t.Fatalf("expired row: %q", got)
	}
	if got := LivePendingToken([]*EmailVerification{other}, PurposeReset, "forgetPassword-1-1", now); got != "" {
		t.Fatalf("other task: %q", got)
	}
	if got := LivePendingToken([]*EmailVerification{register}, PurposeReset, "forgetPassword-1-1", now); got != "" {
		t.Fatalf("other purpose: %q", got)
	}
}
