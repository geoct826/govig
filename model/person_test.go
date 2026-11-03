package model

import (
	"errors"
	"os"
	"testing"

	"github.com/geoct826/govig/internal/dstest"
)

func TestMain(m *testing.M) {
	os.Exit(dstest.Main(m))
}

func TestPersonSaveClaimsEmail(t *testing.T) {
	ctx := dstest.Context(t)
	a := &Person{Id: mustID(t), Email: "ada@example.com", FirstName: "Ada", LastName: "Lovelace"}
	if err := PersonSave(ctx, a); err != nil {
		t.Fatal(err)
	}
	got, err := PersonGet(ctx, a.Id)
	if err != nil || got.Email != "ada@example.com" {
		t.Fatalf("get: %+v %v", got, err)
	}
	b := &Person{Id: mustID(t), Email: "Ada@Example.com", FirstName: "Other", LastName: "Person"}
	if err := PersonSave(ctx, b); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("second claim: %v", err)
	}
}

func TestPersonsPageTwoPages(t *testing.T) {
	ctx := dstest.Context(t)
	for _, email := range []string{"a@example.com", "b@example.com", "c@example.com"} {
		p := &Person{Id: mustID(t), Email: email, FirstName: "A", LastName: "B"}
		if err := PersonSave(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	page1, next, err := PersonsPage(ctx, 2, "")
	if err != nil || len(page1) != 2 || next == "" {
		t.Fatalf("page1: n=%d next=%q err=%v", len(page1), next, err)
	}
	if page1[0].Email != "a@example.com" || page1[1].Email != "b@example.com" {
		t.Fatalf("page1 order: %s %s", page1[0].Email, page1[1].Email)
	}
	page2, next, err := PersonsPage(ctx, 2, next)
	if err != nil || len(page2) != 1 || next != "" {
		t.Fatalf("page2: n=%d next=%q err=%v", len(page2), next, err)
	}
	if page2[0].Email != "c@example.com" {
		t.Fatalf("page2: %s", page2[0].Email)
	}
}

func mustID(t *testing.T) string {
	t.Helper()
	id, err := RandomID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}
