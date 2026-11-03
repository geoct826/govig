package cache

import (
	"os"
	"testing"
	"time"

	"github.com/geoct826/govig/internal/dstest"
)

func TestMain(m *testing.M) {
	os.Exit(dstest.Main(m))
}

func TestAccessSessionRoundTrip(t *testing.T) {
	ctx := dstest.Context(t)
	if err := PutAccessSession(ctx, "s1", "u1", time.Minute); err != nil {
		t.Fatal(err)
	}
	ok, err := AccessSessionAlive(ctx, "s1", "u1")
	if err != nil || !ok {
		t.Fatalf("alive: %v %v", ok, err)
	}
	ok, err = AccessSessionAlive(ctx, "s1", "other")
	if err != nil || ok {
		t.Fatalf("other user: %v %v", ok, err)
	}
	if err := ForgetAccessSession(ctx, "s1"); err != nil {
		t.Fatal(err)
	}
	ok, err = AccessSessionAlive(ctx, "s1", "u1")
	if err != nil || ok {
		t.Fatalf("forgot: %v %v", ok, err)
	}
}
