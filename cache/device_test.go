package cache

import (
	"testing"

	"github.com/geoct826/govig/internal/dstest"
)

func TestDeviceMintLimitOverrideRoundTrip(t *testing.T) {
	ctx := dstest.Context(t)
	if _, ok, err := GetDeviceMintLimitOverride(ctx); err != nil || ok {
		t.Fatalf("empty: ok=%v err=%v", ok, err)
	}
	if err := SetDeviceMintLimitOverride(ctx, 100); err != nil {
		t.Fatal(err)
	}
	limit, ok, err := GetDeviceMintLimitOverride(ctx)
	if err != nil || !ok || limit != 100 {
		t.Fatalf("get: limit=%d ok=%v err=%v", limit, ok, err)
	}
	if err := ClearDeviceMintLimitOverride(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := GetDeviceMintLimitOverride(ctx); err != nil || ok {
		t.Fatalf("cleared: ok=%v err=%v", ok, err)
	}
}
