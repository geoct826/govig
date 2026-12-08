package account

import (
	"testing"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"

	"google.golang.org/appengine/v2/datastore"
)

func TestSignupTokenStatusValid(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, _ := seedPerson(t, ctx, "signup.status@example.com", false)
	token, err := store.MintSignupToken(ctx, personId)
	if err != nil || token == "" {
		t.Fatalf("mint: %q %v", token, err)
	}
	out, err := (&Resolver{}).SignupTokenStatus(ctx, struct{ Token string }{Token: token})
	if err != nil || out == nil || !out.Valid() || out.Reason() != "" || out.ExpiresAt() == "" {
		t.Fatalf("status: %+v %v", out, err)
	}
}

func TestSignupTokenStatusExpired(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, _ := seedPerson(t, ctx, "signup.expired@example.com", false)
	token, err := store.MintSignupToken(ctx, personId)
	if err != nil {
		t.Fatal(err)
	}
	rows, keys, err := store.PurposeVerifications(ctx, personId, store.PurposeSignup)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows: %+v %v", rows, err)
	}
	row := *rows[0]
	row.ExpiresAt = time.Now().Add(-time.Minute)
	if _, err := datastore.Put(ctx, keys[0], &row); err != nil {
		t.Fatal(err)
	}
	out, err := (&Resolver{}).SignupTokenStatus(ctx, struct{ Token string }{Token: token})
	if err != nil || out == nil || out.Valid() || out.Reason() != "expired" || out.ExpiresAt() == "" {
		t.Fatalf("expired: %+v %v", out, err)
	}
}

func TestSignupTokenStatusGarbage(t *testing.T) {
	ctx := mutationCtx(t, "")
	out, err := (&Resolver{}).SignupTokenStatus(ctx, struct{ Token string }{Token: "not-a-token"})
	if err != nil || out == nil || out.Valid() || out.Reason() != "invalid" || out.ExpiresAt() != "" {
		t.Fatalf("garbage: %+v %v", out, err)
	}
}

func TestSignupTokenStatusDoesNotConsumeComplete(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, _ := seedPerson(t, ctx, "signup.complete@example.com", false)
	token, err := store.MintSignupToken(ctx, personId)
	if err != nil {
		t.Fatal(err)
	}
	out, err := (&Resolver{}).SignupTokenStatus(ctx, struct{ Token string }{Token: token})
	if err != nil || out == nil || !out.Valid() {
		t.Fatalf("status: %+v %v", out, err)
	}
	session, err := (&Resolver{}).PersonCodeComplete(ctx, struct{ Input PersonCodeCompleteInput }{
		Input: PersonCodeCompleteInput{SignupToken: token, FirstName: "Ada", LastName: "Lovelace"},
	})
	if err != nil || session == nil || session.AccessToken() == "" {
		t.Fatalf("complete: %+v %v", session, err)
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil || !person.Validated || person.FirstName != "Ada" {
		t.Fatalf("person: %+v %v", person, err)
	}
}

func TestSignupTokenStatusRateLimited(t *testing.T) {
	ctx := dstest.Context(t)
	ip := "203.0.113.50"
	for i := 0; i < store.SignupTokenStatusIPLimit; i++ {
		allowed, err := store.SignupTokenStatusRateAllowed(ctx, ip)
		if err != nil || !allowed {
			t.Fatalf("hit %d: %v %v", i, allowed, err)
		}
	}
	allowed, err := store.SignupTokenStatusRateAllowed(ctx, ip)
	if err != nil || allowed {
		t.Fatalf("over limit: %v %v", allowed, err)
	}
}