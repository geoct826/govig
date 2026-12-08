package helper

import (
	"errors"
	"net/http"
	"testing"
)

func TestBirdResult(t *testing.T) {
	if err := birdResult(http.StatusAccepted, "202 Accepted", []byte("ok"), nil); err != nil {
		t.Fatal(err)
	}
	err := birdResult(http.StatusBadRequest, "400 Bad Request", []byte("nope"), nil)
	if err == nil || err.Error() != "bird: status 400 Bad Request: nope" {
		t.Fatalf("status: %v", err)
	}
	readErr := errors.New("closed")
	err = birdResult(http.StatusAccepted, "202 Accepted", nil, readErr)
	if err == nil || !errors.Is(err, readErr) {
		t.Fatalf("read: %v", err)
	}
}

func TestBirdSendURL(t *testing.T) {
	if got := birdSendURL("bk_eu1_abc"); got != birdSendPathEU {
		t.Fatalf("eu: %s", got)
	}
	if got := birdSendURL("bk_us1_abc"); got != birdSendPathUS {
		t.Fatalf("us: %s", got)
	}
}
