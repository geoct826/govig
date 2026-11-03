package service

import (
	"reflect"
	"testing"
)

func TestRootFieldsBasic(t *testing.T) {
	got, err := RootFields(`query { health { status } persons { items { email } } }`, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"health", "persons"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRootFieldsAliasAndArgs(t *testing.T) {
	got, err := RootFields(`mutation M { a: personInvite(input: { email: "a@b.c" }) { accepted } }`, "M")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"personInvite"}) {
		t.Fatalf("got %v", got)
	}
}

func TestRootFieldsFragment(t *testing.T) {
	q := `
fragment Roots on Query { person { email } session { userId } }
query Q { ...Roots health { status } }
`
	got, err := RootFields(q, "Q")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"person", "session", "health"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRootFieldsNeedsOperationName(t *testing.T) {
	_, err := RootFields(`query A { health { status } } query B { person { email } }`, "")
	if err == nil {
		t.Fatal("expected error")
	}
}
