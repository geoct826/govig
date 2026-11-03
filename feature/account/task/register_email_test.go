package task

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/geoct826/govig/helper"
)

func TestRegisterEmailRequiresQueue(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, RegisterEmailPath, nil)
	rec := httptest.NewRecorder()
	RegisterEmail(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestRegisterEmailInvalidAddressSkips(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, RegisterEmailPath, strings.NewReader("email=not-an-email"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-AppEngine-QueueName", "default")
	req.Header.Set("X-AppEngine-TaskName", "register-1-1")
	rec := httptest.NewRecorder()
	RegisterEmail(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestTaskNamesShareStamp(t *testing.T) {
	now := time.Date(2026, 10, 31, 4, 11, 15, 123000000, time.FixedZone("EDT", -4*3600))
	register := RegisterTaskName("ada@example.com", now)
	forget := ForgetPasswordTaskName("ada@example.com", now)
	resend := ResendTaskName("ada@example.com", now)
	invite := InviteTaskName("ada@example.com", now)
	change := EmailChangeTaskName("ada@example.com", now)
	changed := EmailChangedTaskName("ada@example.com", now)
	const stamp = "-20261031081115123"
	if !strings.HasSuffix(register, stamp) || !strings.HasSuffix(forget, stamp) || !strings.HasSuffix(resend, stamp) || !strings.HasSuffix(invite, stamp) || !strings.HasSuffix(change, stamp) || !strings.HasSuffix(changed, stamp) {
		t.Fatalf("register %s forget %s resend %s invite %s change %s changed %s", register, forget, resend, invite, change, changed)
	}
}

func TestRegisterTaskName(t *testing.T) {
	now := time.Date(2026, 10, 31, 4, 11, 15, 123000000, time.UTC)
	got := RegisterTaskName("ada@example.com", now)
	want := "register-" + helper.FNVHash("ada@example.com") + "-20261031041115123"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
