package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dev.env")
	body := "# comment\n\nPUBLIC_BASE_URL=http://localhost:5173\nCORS_ORIGINS='http://localhost:5173'\nEMPTY=\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if got["PUBLIC_BASE_URL"] != "http://localhost:5173" || got["CORS_ORIGINS"] != "http://localhost:5173" {
		t.Fatalf("%v", got)
	}
	if _, ok := got["EMPTY"]; !ok || got["EMPTY"] != "" {
		t.Fatalf("empty value: %v", got)
	}
}

func TestMergeConfigShellWins(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "http://shell/")
	file := map[string]string{"PUBLIC_BASE_URL": "http://file/", "CORS_ORIGINS": "*"}
	got := mergeConfig(file, true)
	if got["PUBLIC_BASE_URL"] != "http://shell/" || got["CORS_ORIGINS"] != "*" {
		t.Fatalf("%v", got)
	}
}

func TestViteEnvSetsViteKeys(t *testing.T) {
	t.Setenv("VITE_GA_MEASUREMENT_ID", "stale")
	t.Setenv("VITE_GOOGLE_ADS_ID", "stale-ads")
	got := viteEnv(map[string]string{
		"GA_MEASUREMENT_ID":           "G-ABC",
		"GOOGLE_ADS_ID":               "AW-1",
		"GOOGLE_ADS_CONVERSIONS":      "sign_up:Lb1",
		"GOOGLE_SITE_VERIFICATION":    "tok_en",
	})
	want := map[string]string{
		"VITE_GA_MEASUREMENT_ID":           "G-ABC",
		"VITE_GOOGLE_ADS_ID":               "AW-1",
		"VITE_GOOGLE_ADS_CONVERSIONS":      "sign_up:Lb1",
		"VITE_GOOGLE_SITE_VERIFICATION":    "tok_en",
	}
	found := map[string]string{}
	for _, entry := range got {
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if _, need := want[k]; need {
			if _, dup := found[k]; dup {
				t.Fatalf("duplicate %s", k)
			}
			found[k] = v
		}
	}
	for k, v := range want {
		if found[k] != v {
			t.Fatalf("%s=%q want %q", k, found[k], v)
		}
	}
}

func TestWithEnvReplacesKey(t *testing.T) {
	got := withEnv([]string{"A=1", "B=2", "A=old"}, "A", "3", "C", "4")
	want := map[string]string{"A": "3", "B": "2", "C": "4"}
	seen := map[string]string{}
	for _, entry := range got {
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			t.Fatalf("bad entry %q", entry)
		}
		if _, dup := seen[k]; dup {
			t.Fatalf("duplicate %s", k)
		}
		seen[k] = v
	}
	for k, v := range want {
		if seen[k] != v {
			t.Fatalf("%s=%q want %q (all %v)", k, seen[k], v, seen)
		}
	}
}
