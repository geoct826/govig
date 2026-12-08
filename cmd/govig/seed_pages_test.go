package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/geoct826/govig/feature/pages"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

func TestSeedPageFixturesPassPrepare(t *testing.T) {
	for _, page := range pages.SeedPageFixtures() {
		row := page.Page
		if err := model.PrepareSitePage(&row); err != nil {
			t.Fatalf("page %q: %v", page.Page.Slug, err)
		}
		for i, block := range page.Blocks {
			b := block
			b.PageId = row.Id
			b.Id = ""
			if err := model.PrepareSiteBlock(&b); err != nil {
				t.Fatalf("page %q block %d: %v", row.Slug, i, err)
			}
		}
	}
}

type memSeedStore struct {
	slugs    map[string]bool
	pages    []cloudSitePage
	blocks   []cloudSiteBlock
	writeErr error
}

func (m *memSeedStore) slugExists(_ context.Context, slug string) (bool, error) {
	return m.slugs[slug], nil
}

func (m *memSeedStore) putPageWithBlocks(_ context.Context, page cloudSitePage, blocks []cloudSiteBlock, overwrite bool) (bool, error) {
	if m.writeErr != nil {
		return false, m.writeErr
	}
	_, existed := m.slugs[page.Slug]
	if existed && !overwrite {
		return false, nil
	}
	m.slugs[page.Slug] = true
	if existed {
		kept := make([]cloudSitePage, 0, len(m.pages))
		for _, existing := range m.pages {
			if existing.Slug != page.Slug {
				kept = append(kept, existing)
			}
		}
		m.pages = append(kept, page)
		keptBlocks := make([]cloudSiteBlock, 0, len(m.blocks))
		for _, existing := range m.blocks {
			if existing.PageId != page.ID {
				keptBlocks = append(keptBlocks, existing)
			}
		}
		m.blocks = append(keptBlocks, blocks...)
		return false, nil
	}
	m.pages = append(m.pages, page)
	m.blocks = append(m.blocks, blocks...)
	return true, nil
}

func TestSeedPagesIntoRetriesFailedWrite(t *testing.T) {
	writeErr := errors.New("block write failed")
	store := &memSeedStore{slugs: map[string]bool{}, writeErr: writeErr}
	if _, err := seedPagesInto(t.Context(), store, false); !errors.Is(err, writeErr) || len(store.slugs) != 0 {
		t.Fatalf("after failed write: %v, slugs %v", err, store.slugs)
	}
	store.writeErr = nil
	result, err := seedPagesInto(t.Context(), store, false)
	if err != nil || result.Skipped != 0 || len(store.pages) != len(pages.SeedPageFixtures()) {
		t.Fatalf("retry: %+v, %v", result, err)
	}
}

func TestSeedPagesIntoInsertsThenSkipsBySlug(t *testing.T) {
	store := &memSeedStore{slugs: map[string]bool{}}
	ctx := context.Background()

	first, err := seedPagesInto(ctx, store, false)
	if err != nil {
		t.Fatal(err)
	}
	wantPages := len(pages.SeedPageFixtures())
	wantBlocks := 0
	for _, page := range pages.SeedPageFixtures() {
		wantBlocks += len(page.Blocks)
	}
	if first.Skipped != 0 || first.Inserted != wantPages+wantBlocks {
		t.Fatalf("first: %+v want inserted=%d", first, wantPages+wantBlocks)
	}
	if len(store.pages) != wantPages || len(store.blocks) != wantBlocks {
		t.Fatalf("store pages=%d blocks=%d", len(store.pages), len(store.blocks))
	}

	second, err := seedPagesInto(ctx, store, false)
	if err != nil {
		t.Fatal(err)
	}
	if second.Inserted != 0 || second.Skipped != wantPages {
		t.Fatalf("second: %+v want skipped=%d", second, wantPages)
	}
}

func TestSeedPagesIntoSkipsExistingSlugOnly(t *testing.T) {
	store := &memSeedStore{slugs: map[string]bool{"home": true}}
	got, err := seedPagesInto(context.Background(), store, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Skipped != 1 {
		t.Fatalf("skipped home: %+v", got)
	}
	for _, page := range store.pages {
		if page.Slug == "home" {
			t.Fatal("must not re-insert home")
		}
	}
	if got.Inserted == 0 {
		t.Fatal("expected other fixtures inserted")
	}
}

func TestSeedPagesIntoOverwriteReplacesSlug(t *testing.T) {
	store := &memSeedStore{slugs: map[string]bool{"home": true}}
	store.pages = []cloudSitePage{{ID: "home", Slug: "home", Title: "Old"}}
	store.blocks = []cloudSiteBlock{{ID: "old", PageId: "home", PropsJSON: "stale"}}
	got, err := seedPagesInto(context.Background(), store, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Skipped != 0 || got.Updated == 0 {
		t.Fatalf("overwrite: %+v", got)
	}
	var home *cloudSitePage
	for i := range store.pages {
		if store.pages[i].Slug == "home" {
			if home != nil {
				t.Fatal("duplicate home")
			}
			home = &store.pages[i]
		}
	}
	if home == nil || home.Title == "Old" {
		t.Fatalf("home: %+v", home)
	}
	for _, block := range store.blocks {
		if block.PropsJSON == "stale" {
			t.Fatal("stale home block kept")
		}
	}
}

func TestSeedPagesLocalOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != seedPagesLocalPath {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get(service.BootstrapSecretHeader) != "test-secret" {
			t.Fatalf("secret header %q", r.Header.Get(service.BootstrapSecretHeader))
		}
		_ = json.NewEncoder(w).Encode(seedPagesResult{Inserted: 3, Skipped: 1})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GOVIG_API_URL", srv.URL)
	t.Setenv("BOOTSTRAP_SECRET", "test-secret")
	if err := seedPagesLocal(t.TempDir(), false); err != nil {
		t.Fatal(err)
	}
}

func TestSeedPagesLocalHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GOVIG_API_URL", srv.URL)
	t.Setenv("BOOTSTRAP_SECRET", "test-secret")
	err := seedPagesLocal(t.TempDir(), false)
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("got %v", err)
	}
}

func TestReadLocalBootstrapSecretFromEnv(t *testing.T) {
	t.Setenv("BOOTSTRAP_SECRET", "from-env")
	got, err := readLocalBootstrapSecret(t.TempDir())
	if err != nil || got != "from-env" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestRunSeedPagesRequiresNoProjectUsesLocal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(seedPagesResult{Inserted: 0, Skipped: 7})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GOVIG_API_URL", srv.URL)
	t.Setenv("BOOTSTRAP_SECRET", "test-secret")
	if err := runSeedPages(t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}
}
