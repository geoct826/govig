package model

import (
	"errors"
	"testing"

	"google.golang.org/appengine/v2"
	"google.golang.org/appengine/v2/datastore"
)

func TestMissingEntities(t *testing.T) {
	if err := missingEntities(nil); err != nil {
		t.Fatalf("nil: %v", err)
	}
	if err := missingEntities(appengine.MultiError{datastore.ErrNoSuchEntity, nil}); err != nil {
		t.Fatalf("absent rows: %v", err)
	}
	boom := errors.New("boom")
	if err := missingEntities(appengine.MultiError{datastore.ErrNoSuchEntity, boom}); !errors.Is(err, boom) {
		t.Fatalf("other error: %v", err)
	}
	if err := missingEntities(boom); !errors.Is(err, boom) {
		t.Fatalf("single error: %v", err)
	}
}
