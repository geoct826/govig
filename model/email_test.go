package model

import "testing"

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Ada@Example.com ")
	if err != nil || got != "ada@example.com" {
		t.Fatalf("normalize: %q %v", got, err)
	}
	if _, err := NormalizeEmail("not-an-email"); err == nil {
		t.Fatal("expected invalid email")
	}
}
