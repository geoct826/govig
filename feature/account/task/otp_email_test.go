package task

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/geoct826/govig/helper"
)

func TestOTPEmailRequiresQueue(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, OTPEmailPath, nil)
	rec := httptest.NewRecorder()
	OTPEmail(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestOTPEmailInvalidAddressSkips(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, OTPEmailPath, strings.NewReader("email=not-an-email"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-AppEngine-QueueName", "default")
	req.Header.Set("X-AppEngine-TaskName", "otp-1-1")
	rec := httptest.NewRecorder()
	OTPEmail(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestOTPTaskName(t *testing.T) {
	now := time.Date(2026, 10, 31, 4, 11, 15, 123000000, time.UTC)
	got := OTPTaskName("ada@example.com", now)
	want := "otp-" + helper.FNVHash("ada@example.com") + "-20261031041115123"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
