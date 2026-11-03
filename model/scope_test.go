package model

import (
	"errors"
	"testing"
)

func TestPermCovers(t *testing.T) {
	if !PermCovers(PermAdmin, PermRead) || !PermCovers(PermRead, PermRead) {
		t.Fatal("higher or equal should cover")
	}
	if PermCovers(PermRead, PermAdmin) || PermCovers(0, PermRead) {
		t.Fatal("lower should not cover")
	}
}

func TestScopeSaveRejectsUnknownModel(t *testing.T) {
	SetKnownScopeModels([]string{"person"})
	t.Cleanup(func() { SetKnownScopeModels(nil) })
	err := ScopeSave(nil, "u1", "event", PermRead)
	if !errors.Is(err, ErrUnknownScopeModel) {
		t.Fatalf("got %v", err)
	}
}

func TestScopeSaveRejectsInvalidPermission(t *testing.T) {
	SetKnownScopeModels([]string{"person"})
	t.Cleanup(func() { SetKnownScopeModels(nil) })
	err := ScopeSave(nil, "u1", "person", 4)
	if !errors.Is(err, ErrInvalidScopePermission) {
		t.Fatalf("got %v", err)
	}
	if !ValidScopePermission(PermNone) || !ValidScopePermission(PermAdmin) {
		t.Fatal("0–3 should be valid")
	}
}
