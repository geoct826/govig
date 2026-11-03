package main

import (
	"strings"
	"testing"

	passwordvalidator "github.com/wagslane/go-password-validator"
)

func TestRandomAdminPassword(t *testing.T) {
	got, err := randomAdminPassword()
	if err != nil {
		t.Fatal(err)
	}
	if got == "" || strings.ContainsAny(got, "/+") {
		t.Fatalf("password %q", got)
	}
	if err := passwordvalidator.Validate(got, bootstrapMinEntropy); err != nil {
		t.Fatal(err)
	}
}

func TestBootstrapAdminRequiresEmail(t *testing.T) {
	err := runBootstrapAdmin(".", nil)
	if err == nil || !strings.Contains(err.Error(), "--email") {
		t.Fatalf("got %v", err)
	}
}
