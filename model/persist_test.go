package model

import (
	"errors"
	"testing"
	"time"

	"github.com/geoct826/govig/internal/dstest"
)

func TestPersonSaveEmailMovesClaim(t *testing.T) {
	ctx := dstest.Context(t)
	p := &Person{Id: mustID(t), Email: "ada@example.com", FirstName: "Ada", LastName: "Lovelace"}
	if err := PersonSave(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := PersonSaveEmail(ctx, p, "ada.new@example.com"); err != nil {
		t.Fatal(err)
	}
	id, err := PersonEmailCheck(ctx, "ada.new@example.com")
	if err != nil || id != p.Id {
		t.Fatalf("new claim: %s %v", id, err)
	}
	old, err := PersonEmailCheck(ctx, "ada@example.com")
	if err != nil || old != "" {
		t.Fatalf("old claim: %s %v", old, err)
	}
	other := &Person{Id: mustID(t), Email: "ada.new@example.com", FirstName: "Other", LastName: "Person"}
	if err := PersonSave(ctx, other); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("taken: %v", err)
	}
}

func TestUserSaveRoundTrip(t *testing.T) {
	ctx := dstest.Context(t)
	personId := mustID(t)
	userId, err := UserSave(ctx, personId)
	if err != nil || userId != personId {
		t.Fatalf("save: %s %v", userId, err)
	}
	got, err := UserGetByPersonId(ctx, personId)
	if err != nil || got == nil || got.UserId != personId {
		t.Fatalf("get: %+v %v", got, err)
	}
}

func TestScopeSaveRoundTrip(t *testing.T) {
	ctx := dstest.Context(t)
	SetKnownScopeModels([]string{"person", "scope", "session"})
	t.Cleanup(func() { SetKnownScopeModels(nil) })
	userId := mustID(t)
	if err := ScopeSave(ctx, userId, "person", PermAdmin); err != nil {
		t.Fatal(err)
	}
	got, err := ScopeGetFromUserId(ctx, "person", userId)
	if err != nil || got != PermAdmin {
		t.Fatalf("get: %d %v", got, err)
	}
}

// Put then ScopesGetFromUserId with no sleep: GetMulti on known keys, not UserId query.
func TestScopesGetFromUserIdImmediate(t *testing.T) {
	ctx := dstest.Context(t)
	SetKnownScopeModels([]string{"person", "scope", "session"})
	t.Cleanup(func() { SetKnownScopeModels(nil) })
	userId := mustID(t)
	if err := ScopeSave(ctx, userId, "person", PermAdmin); err != nil {
		t.Fatal(err)
	}
	if err := ScopeSave(ctx, userId, "scope", PermWrite); err != nil {
		t.Fatal(err)
	}
	list, err := ScopesGetFromUserId(ctx, userId)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, entry := range list {
		got[entry] = true
	}
	if !got["person:3"] || !got["scope:2"] {
		t.Fatalf("immediate list: %v", list)
	}
}

func TestSessionSaveRoundTrip(t *testing.T) {
	ctx := dstest.Context(t)
	token, sessionId, _, err := SessionSave(ctx, "u1", "", "")
	if err != nil || token == "" || sessionId == "" {
		t.Fatalf("save: %s %s %v", token, sessionId, err)
	}
	state, err := SessionCheck(ctx, sessionId, token)
	if err != nil || state != SessionCurrent {
		t.Fatalf("check: %v %v", state, err)
	}
	n, err := SessionsDeleteExpired(ctx, time.Now().Add(time.Hour), 0)
	if err != nil || n != 0 {
		t.Fatalf("live session deleted: %d %v", n, err)
	}
}

func TestSessionsOpenedTogetherRemainIndependent(t *testing.T) {
	ctx := dstest.Context(t)
	type saved struct {
		id, token string
		err       error
	}
	results := make(chan saved, 2)
	for _, device := range []string{"first", "second"} {
		go func() {
			token, id, _, err := SessionSave(ctx, "same-user", device, "")
			results <- saved{id, token, err}
		}()
	}
	first, second := <-results, <-results
	if first.err != nil || second.err != nil || first.id == second.id {
		t.Fatalf("sessions must be distinct: %q, %q, errors %v, %v", first.id, second.id, first.err, second.err)
	}
	for _, session := range []saved{first, second} {
		if state, err := SessionCheck(ctx, session.id, session.token); err != nil || state != SessionCurrent {
			t.Fatalf("session state %v, err %v", state, err)
		}
	}
	if err := SessionDelete(ctx, first.id); err != nil {
		t.Fatal(err)
	}
	if state, err := SessionCheck(ctx, second.id, second.token); err != nil || state != SessionCurrent {
		t.Fatalf("other session state %v, err %v", state, err)
	}
}
