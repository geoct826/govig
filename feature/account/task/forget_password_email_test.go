package task

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/geoct826/govig/helper"
)

func TestForgetPasswordEmailRequiresQueue(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, ForgetPasswordEmailPath, nil)
	rec := httptest.NewRecorder()
	ForgetPasswordEmail(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestForgetPasswordTaskName(t *testing.T) {
	now := time.Date(2026, 10, 31, 4, 11, 15, 123000000, time.UTC)
	got := ForgetPasswordTaskName("ada@example.com", now)
	want := "forgetPassword-" + helper.FNVHash("ada@example.com") + "-20261031041115123"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
