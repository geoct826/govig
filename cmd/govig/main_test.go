package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSuperviseReportsWatchLimit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	watchLimit := make(chan struct{}, 1)
	cmd, err := start("expo", t.TempDir(), nil, watchLimit, "sh", "-c", `printf '%s\n' 'Error: ENOSPC: watch /project' >&2; exec sleep 30`)
	if err != nil {
		t.Fatal(err)
	}
	if err := supervise(ctx, watchLimit, cmd); !errors.Is(err, errDevWatchLimit) {
		t.Fatalf("got %v, want %v", err, errDevWatchLimit)
	}
}

func TestWithExpoHeap(t *testing.T) {
	cases := []struct{ in, want string }{
		{in: "", want: "--max-old-space-size=3072"},
		{in: "--inspect", want: "--inspect --max-old-space-size=3072"},
		{in: "--max-old-space-size=512", want: "--max-old-space-size=512"},
	}
	for _, tc := range cases {
		env := withExpoHeap(nil)
		if tc.in != "" {
			env = withExpoHeap([]string{"NODE_OPTIONS=" + tc.in})
		}
		got := ""
		for _, entry := range env {
			if value, ok := strings.CutPrefix(entry, "NODE_OPTIONS="); ok {
				got = value
			}
		}
		if got != tc.want {
			t.Fatalf("NODE_OPTIONS %q -> %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDevWatchIgnore(t *testing.T) {
	ignore := regexp.MustCompile(devWatchIgnore)
	for path, want := range map[string]bool{
		"/project/node_modules":                   true,
		"/project/tools/node_modules/nested":      true,
		"/project/apps/mobile/app/index.tsx":      true,
		"/project/apps/mobile-backend/handler.go": false,
		"/project/feature/account/schema.graphql": false,
		"/project/main.go":                        false,
	} {
		if got := ignore.MatchString(path); got != want {
			t.Errorf("ignores %s = %t, want %t", path, got, want)
		}
	}
}

func TestFeatureSchemaNames(t *testing.T) {
	root := t.TempDir()
	writeSchema(t, root, "account")
	if err := os.MkdirAll(filepath.Join(root, "feature", "notes"), 0o755); err != nil {
		t.Fatal(err)
	}

	names, err := featureSchemaNames(root)
	if err != nil {
		t.Fatal(err)
	}
	if !sameNames(names, []string{"account"}) {
		t.Fatalf("names %v", names)
	}
}

func TestEnsureExpoDependenciesInstallsOnce(t *testing.T) {
	bin := t.TempDir()
	mobileDir := t.TempDir()
	npm := `#!/bin/sh
set -eu
test "$*" = 'ci --no-audit --no-fund'
echo installed >> install.log
mkdir -p node_modules/.bin
touch node_modules/.bin/expo node_modules/.bin/graphql-codegen
`
	if err := os.WriteFile(filepath.Join(bin, "npm"), []byte(npm), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for range 2 {
		if err := ensureExpoDependencies(ctx, mobileDir); err != nil {
			t.Fatal(err)
		}
	}
	log, err := os.ReadFile(filepath.Join(mobileDir, "install.log"))
	if err != nil {
		t.Fatal(err)
	}
	if string(log) != "installed\n" {
		t.Fatalf("expected one npm ci run in the Expo app, got %q", log)
	}
}

func TestWatchFeatureSchemas(t *testing.T) {
	root := t.TempDir()
	writeSchema(t, root, "account")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	var calls int
	fail := false
	go watchFeatureSchemas(ctx, root, []string{"account"}, 10*time.Millisecond, func(string) error {
		mu.Lock()
		defer mu.Unlock()
		calls++
		if fail {
			return os.ErrInvalid
		}
		return nil
	})

	time.Sleep(40 * time.Millisecond)
	if got := callCount(&mu, &calls); got != 0 {
		t.Fatalf("unchanged set generated %d times", got)
	}

	writeSchema(t, root, "billing")
	if got := waitCalls(&mu, &calls, 1, time.Second); got != 1 {
		t.Fatalf("added schema generated %d times", got)
	}
	time.Sleep(40 * time.Millisecond)
	if got := callCount(&mu, &calls); got != 1 {
		t.Fatalf("added schema generated again, %d times", got)
	}

	mu.Lock()
	fail = true
	mu.Unlock()
	writeSchema(t, root, "calendar")
	if got := waitCalls(&mu, &calls, 2, time.Second); got != 2 {
		t.Fatalf("failed generate ran %d times", got)
	}
	time.Sleep(40 * time.Millisecond)
	if got := callCount(&mu, &calls); got != 2 {
		t.Fatalf("failed generate retried, %d times", got)
	}
}

func writeSchema(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, "feature", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "schema.graphql"), []byte("extend type Query { ping: String }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func callCount(mu *sync.Mutex, calls *int) int {
	mu.Lock()
	defer mu.Unlock()
	return *calls
}

func waitCalls(mu *sync.Mutex, calls *int, want int, limit time.Duration) int {
	deadline := time.Now().Add(limit)
	for {
		got := callCount(mu, calls)
		if got >= want || time.Now().After(deadline) {
			return got
		}
		time.Sleep(5 * time.Millisecond)
	}
}
