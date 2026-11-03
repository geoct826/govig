package model

import (
	"errors"
	"testing"

	"github.com/geoct826/govig/variables"

	"google.golang.org/appengine/v2/datastore"
)

func TestPageLimit(t *testing.T) {
	if got := PageLimit(0); got != variables.PageLimitDefault {
		t.Fatalf("missing limit: %d", got)
	}
	if got := PageLimit(-4); got != variables.PageLimitDefault {
		t.Fatalf("negative limit: %d", got)
	}
	if got := PageLimit(10); got != 10 {
		t.Fatalf("in range: %d", got)
	}
	if got := PageLimit(variables.PageLimitMax + 1); got != variables.PageLimitMax {
		t.Fatalf("above max: %d", got)
	}
}

func TestApplyPageRejectsCursor(t *testing.T) {
	_, _, err := ApplyPage(datastore.NewQuery("Person"), 10, "not-a-cursor")
	if !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("invalid cursor: %v", err)
	}
}
