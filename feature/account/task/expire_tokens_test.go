package task

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExpireTokensRequiresTask(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, ExpireTokensPath, nil)
	rec := httptest.NewRecorder()
	ExpireTokens(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}
