package main

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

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
