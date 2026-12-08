package main

import (
	"strings"
	"testing"
)

func TestProductAPIURL(t *testing.T) {
	const config = "config/stage.env"
	for _, tc := range []struct {
		value string
		want  string
	}{
		{"https://api-stage.example.com/graphql", "https://api-stage.example.com/graphql"},
		{" https://api-stage.example.com/graphql/ ", "https://api-stage.example.com/graphql"},
		{"", ""},
		{"http://api-stage.example.com/graphql", ""},
		{"https://localhost/graphql", ""},
		{"https://127.0.0.1/graphql", ""},
		{"https://[::1]/graphql", ""},
		{"https://api-stage.example.com/", ""},
		{"https://api-stage.example.com/graphql?key=secret", ""},
		{"https://user:secret@api-stage.example.com/graphql", ""},
		{"https://api-stage.example.com/graphql#debug", ""},
	} {
		got, err := productAPIURL(map[string]string{expoAPIKey: tc.value}, config)
		if tc.want == "" {
			if err == nil || !strings.Contains(err.Error(), config) || strings.Contains(err.Error(), "secret") {
				t.Errorf("%q: expected a config error without credentials, got %v", tc.value, err)
			}
		} else if err != nil || got != tc.want {
			t.Errorf("%q: got %q, %v, want %q", tc.value, got, err, tc.want)
		}
	}
}

func TestProductBuildRequiresAnExplicitReleaseEnvironment(t *testing.T) {
	for _, args := range [][]string{{"product"}, {"product", "dev"}, {"product", "../prod"}, {"other", "stage"}} {
		if err := runBuildCommand(t.TempDir(), args); err == nil || !strings.HasPrefix(err.Error(), "usage:") {
			t.Errorf("%v: expected usage error, got %v", args, err)
		}
	}
}

func TestProductSiteURL(t *testing.T) {
	got, err := productSiteURL("https://product.example.com/", "config/prod.env")
	if err != nil || got != "https://product.example.com" {
		t.Fatalf("origin = %q, err = %v", got, err)
	}
	for _, value := range []string{"", "http://example.com", "https://user@example.com", "https://example.com/page", "https://example.com/?q=1", "https://example.com/#section"} {
		if _, err := productSiteURL(value, "config/prod.env"); err == nil {
			t.Errorf("accepted invalid origin %q", value)
		}
	}
}
