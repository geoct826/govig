package account

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

func TestPersonWithoutUserReturnsNil(t *testing.T) {
	got, err := (&Resolver{}).Person(context.Background())
	if err != nil || got != nil {
		t.Fatalf("person: %v %v", got, err)
	}
}

func TestRequireEmptyUser(t *testing.T) {
	c := newContext(context.Background(), "RequireEmpty")
	if err := requireUser(c, ""); err == nil || err.Error() != "invalid token" {
		t.Fatalf("requireUser: %v", err)
	}
	if err := requireUser(c, "u1"); err != nil {
		t.Fatalf("requireUser ok: %v", err)
	}
	err := require(c, "", "person", model.PermRead)
	if err == nil || err.Error() != "invalid token" {
		t.Fatalf("empty user: %v", err)
	}
}

func TestRequireSelfOrOwnTarget(t *testing.T) {
	c := newContext(context.Background(), "RequireSelfOr")
	if err := requireSelfOr(c, "u1", "u1", "session", model.PermAdmin); err != nil {
		t.Fatalf("self: %v", err)
	}
	if err := requireSelfOr(c, "", "u1", "session", model.PermAdmin); err == nil || err.Error() != "invalid token" {
		t.Fatalf("empty caller: %v", err)
	}
}

func TestOptionalUserId(t *testing.T) {
	id := " other "
	if got := optionalUserId("me", &id); got != "other" {
		t.Fatalf("set: %q", got)
	}
	empty := "  "
	if got := optionalUserId("me", &empty); got != "me" {
		t.Fatalf("blank: %q", got)
	}
	if got := optionalUserId("me", nil); got != "me" {
		t.Fatalf("nil: %q", got)
	}
}

func TestAllowsSelfOrOwnTarget(t *testing.T) {
	c := newContext(context.Background(), "AllowsSelfOr")
	if !allowsSelfOr(c, "u1", "u1", "session", model.PermRead) {
		t.Fatal("self should allow without a scope row")
	}
}

func TestScopeDetails(t *testing.T) {
	got := scopeDetails([]string{"person:1", "scope:3"})
	if len(got) != 2 {
		t.Fatalf("len %d", len(got))
	}
	if got[0].model != "person" || got[0].permission != 1 || got[1].model != "scope" || got[1].permission != 3 {
		t.Fatalf("person=%+v scope=%+v", got[0], got[1])
	}
	skipped := scopeDetails([]string{"nocolon", "person:2"})
	if len(skipped) != 1 || skipped[0].model != "person" || skipped[0].permission != 2 {
		t.Fatalf("malformed scope: %+v", skipped)
	}
}

func TestCleanNameInvalid(t *testing.T) {
	c := newContext(context.Background(), "CleanName")
	_, err := cleanName(c, "first name", "")
	api, ok := err.(*service.APIError)
	if !ok || api.Code != EventInputInvalid || api.Message != "first name is invalid" {
		t.Fatalf("cleanName: %#v", err)
	}
}

func TestFailInvalidToken(t *testing.T) {
	c := newContext(context.Background(), "Token")
	err := failInvalidToken(c, EventTokenRejected)
	api, ok := err.(*service.APIError)
	if !ok || api.Code != service.EventAuthError || api.Message != "invalid token" {
		t.Fatalf("failInvalidToken: %#v", err)
	}
}

func TestValidatePasswordLength(t *testing.T) {
	unit := "Abcdef1!"
	within := strings.Repeat(unit, store.PasswordMaxBytes/len(unit)+1)
	within = within[:store.PasswordMaxBytes]
	if err := validatePassword(within); err != nil {
		t.Fatalf("%d bytes: %v", len(within), err)
	}
	want := fmt.Sprintf("password must be at most %d bytes", store.PasswordMaxBytes)
	if err := validatePassword(within + "x"); err == nil || err.Error() != want {
		t.Fatalf("over max: %v", err)
	}
	if err := validatePassword("a"); err == nil {
		t.Fatal("low entropy accepted")
	}
}
