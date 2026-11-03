package task

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/geoct826/govig/helper"
)

func TestEmailChangedRequiresQueue(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, EmailChangedPath, nil)
	rec := httptest.NewRecorder()
	EmailChanged(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestEmailChangedInvalidAddressSkips(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, EmailChangedPath, strings.NewReader("old=not-an-email&next=ada@example.com"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-AppEngine-QueueName", "default")
	req.Header.Set("X-AppEngine-TaskName", "emailChanged-1-1")
	rec := httptest.NewRecorder()
	EmailChanged(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestEmailChangedTaskName(t *testing.T) {
	now := time.Date(2026, 10, 31, 4, 11, 15, 123000000, time.UTC)
	got := EmailChangedTaskName("ada@example.com", now)
	want := "emailChanged-" + helper.FNVHash("ada@example.com") + "-20261031041115123"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
