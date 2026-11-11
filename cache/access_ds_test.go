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

func TestUserScopesRoundTrip(t *testing.T) {
	ctx := dstest.Context(t)
	_, ok, err := UserScopes(ctx, "u-scopes")
	if err != nil || ok {
		t.Fatalf("miss: %v %v", ok, err)
	}
	if err := PutUserScopes(ctx, "u-scopes", []string{"page:2", "person:1"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, ok, err := UserScopes(ctx, "u-scopes")
	if err != nil || !ok || len(got) != 2 || got[0] != "page:2" || got[1] != "person:1" {
		t.Fatalf("got %+v ok=%v err=%v", got, ok, err)
	}
	if err := ForgetUserScopes(ctx, "u-scopes"); err != nil {
		t.Fatal(err)
	}
	_, ok, err = UserScopes(ctx, "u-scopes")
	if err != nil || ok {
		t.Fatalf("forgot: %v %v", ok, err)
	}
	// Empty userId is a no-op.
	if err := PutUserScopes(ctx, "", []string{"page:1"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := UserScopes(ctx, ""); err != nil || ok {
		t.Fatalf("empty: %v %v", ok, err)
	}
}
