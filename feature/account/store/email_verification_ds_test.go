package store

import (
	"os"
	"testing"
	"time"

	"github.com/geoct826/govig/internal/dstest"

	"google.golang.org/appengine/v2/datastore"
)

func TestMain(m *testing.M) {
	os.Exit(dstest.Main(m))
}

func TestMintPendingUsableAndOpen(t *testing.T) {
	ctx := dstest.Context(t)
	token, key, err := MintPending(ctx, "person-1", PurposeRegister, "task-reg-1", "")
	if err != nil || token == "" || key == nil {
		t.Fatalf("mint: %v %v %v", token, key, err)
	}
	ok, err := EmailVerificationUsable(ctx, token, PurposeRegister)
	if err != nil || !ok {
		t.Fatalf("usable: %v %v", ok, err)
	}
	ok, err = EmailVerificationUsable(ctx, token, PurposeInvite)
	if err != nil || ok {
		t.Fatalf("wrong purpose: %v %v", ok, err)
	}
	personId, err := EmailVerificationOpen(ctx, token, PurposeRegister)
	if err != nil || personId != "person-1" {
		t.Fatalf("open: %q %v", personId, err)
	}

	names, err := ReleaseOthers(ctx, "person-1", PurposeRegister, key)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Fatalf("kept row should not enqueue delete names: %v", names)
	}
	rows, _, err := PurposeVerifications(ctx, "person-1", PurposeRegister)
	if err != nil || len(rows) != 1 || rows[0].PendingToken != "" {
		t.Fatalf("release pending: %+v %v", rows, err)
	}
}

func TestMintPendingClearsExpired(t *testing.T) {
	ctx := dstest.Context(t)
	first, key, err := MintPending(ctx, "person-2", PurposeReset, "task-old", "")
	if err != nil {
		t.Fatal(err)
	}
	var row EmailVerification
	if err := datastore.Get(ctx, key, &row); err != nil {
		t.Fatal(err)
	}
	row.ExpiresAt = time.Now().Add(-time.Minute)
	if _, err := datastore.Put(ctx, key, &row); err != nil {
		t.Fatal(err)
	}

	second, _, err := MintPending(ctx, "person-2", PurposeReset, "task-new", "")
	if err != nil || second == "" || second == first {
		t.Fatalf("second mint: %q %v", second, err)
	}
	ok, err := EmailVerificationUsable(ctx, first, PurposeReset)
	if err != nil || ok {
		t.Fatalf("expired token still usable: %v %v", ok, err)
	}
}
