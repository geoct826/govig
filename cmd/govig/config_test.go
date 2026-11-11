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

func TestDeployGCPProjectRequired(t *testing.T) {
	_, err := deployGCPProject(map[string]string{"GCP_PROJECT": ""}, "config/stage.env")
	if err == nil || !strings.Contains(err.Error(), "config/stage.env") {
		t.Fatalf("empty project: %v", err)
	}
	got, err := deployGCPProject(map[string]string{"GCP_PROJECT": " my-project "}, "config/stage.env")
	if err != nil || got != "my-project" {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestReplaceEnvVariablesBlock(t *testing.T) {
	base := "runtime: go125\n\nenv_variables:\n  OLD: 'x'\n  KEEP: 'y'\n\napp_engine_apis: true\n"
	got, err := replaceEnvVariablesBlock(base, "env_variables:\n  NEW: \"z\"\n  GAE_APP_ENGINE_APIS: \"true\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "NEW: \"z\"") || strings.Contains(got, "OLD:") {
		t.Fatalf("%s", got)
	}
	if !strings.Contains(got, "app_engine_apis: true") {
		t.Fatalf("lost handlers section: %s", got)
	}
}

func TestWriteDeployAppYAML(t *testing.T) {
	root := t.TempDir()
	app := "runtime: go125\nenv_variables:\n  PUBLIC_BASE_URL: 'https://old.example'\n\nhandlers:\n- url: /.*\n  script: _go_app\n"
	if err := os.WriteFile(filepath.Join(root, "app.yaml"), []byte(app), 0o644); err != nil {
		t.Fatal(err)
	}
	path, err := writeDeployAppYAML(root, "stage", map[string]string{
		"PUBLIC_BASE_URL": "https://stage.example",
		"CORS_ORIGINS":    "https://stage.example",
		"GCP_PROJECT":     "govig-stage",
	})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != deployAppYAMLName {
		t.Fatalf("path %s", path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	if !strings.Contains(got, `PUBLIC_BASE_URL: "https://stage.example"`) {
		t.Fatalf("%s", got)
	}
	if !strings.Contains(got, `GAE_APP_ENGINE_APIS: "true"`) {
		t.Fatalf("missing GAE_APP_ENGINE_APIS: %s", got)
	}
	if strings.Contains(got, "https://old.example") {
		t.Fatalf("old env leaked: %s", got)
	}
	if !strings.Contains(got, "handlers:") {
		t.Fatalf("lost handlers: %s", got)
	}
}

func TestWriteDeployIgnoreFile(t *testing.T) {
	root := t.TempDir()
	base := "# base\nenv/dev/\nsecrets/\n"
	if err := os.WriteFile(filepath.Join(root, ".gcloudignore"), []byte(base), 0o644); err != nil {
		t.Fatal(err)
	}
	path, err := writeDeployIgnoreFile(root, "stage")
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	if !hasIgnoreLine(got, "env/prod/") {
		t.Fatalf("stage deploy must ignore env/prod/: %s", got)
	}
	if hasIgnoreLine(got, "env/stage/") {
		t.Fatalf("stage deploy must not ignore env/stage/: %s", got)
	}
	if !hasIgnoreLine(got, "env/dev/") {
		t.Fatalf("must ignore env/dev/: %s", got)
	}
}

func hasIgnoreLine(body, pattern string) bool {
	for _, line := range strings.Split(body, "\n") {
		if strings.TrimSpace(line) == pattern {
			return true
		}
	}
	return false
}

func TestEnsureDeploySecrets(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "env", "stage")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := ensureDeploySecrets(root, "stage"); err == nil {
		t.Fatal("expected missing keys error")
	}
	if err := os.WriteFile(filepath.Join(dir, "private.key"), []byte("k"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "public.key"), []byte("k"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ensureDeploySecrets(root, "stage"); err != nil {
		t.Fatal(err)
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
