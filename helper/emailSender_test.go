package helper

import (
	"errors"
	"net/http"
	"testing"
)

func TestSmtp2goResult(t *testing.T) {
	if err := smtp2goResult(http.StatusOK, "200 OK", []byte("ok"), nil); err != nil {
		t.Fatal(err)
	}
	err := smtp2goResult(http.StatusBadRequest, "400 Bad Request", []byte("nope"), nil)
	if err == nil || err.Error() != "smtp2go: status 400 Bad Request: nope" {
		t.Fatalf("status: %v", err)
	}
	readErr := errors.New("closed")
	err = smtp2goResult(http.StatusOK, "200 OK", nil, readErr)
	if err == nil || !errors.Is(err, readErr) {
		t.Fatalf("read: %v", err)
	}
}
