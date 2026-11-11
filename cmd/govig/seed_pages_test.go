package main

import (
	"context"
	"encoding/json"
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
	slugs  map[string]bool
	pages  []cloudSitePage
	blocks []cloudSiteBlock
}

func (m *memSeedStore) slugExists(_ context.Context, slug string) (bool, error) {
	return m.slugs[slug], nil
}

func (m *memSeedStore) putPage(_ context.Context, page cloudSitePage) error {
	m.slugs[page.Slug] = true
	m.pages = append(m.pages, page)
	return nil
}

func (m *memSeedStore) putBlock(_ context.Context, block cloudSiteBlock) error {
	m.blocks = append(m.blocks, block)
	return nil
}

func TestSeedPagesIntoInsertsThenSkipsBySlug(t *testing.T) {
	store := &memSeedStore{slugs: map[string]bool{}}
	ctx := context.Background()

	first, err := seedPagesInto(ctx, store)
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

	second, err := seedPagesInto(ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	if second.Inserted != 0 || second.Skipped != wantPages {
		t.Fatalf("second: %+v want skipped=%d", second, wantPages)
	}
}

func TestSeedPagesIntoSkipsExistingSlugOnly(t *testing.T) {
	store := &memSeedStore{slugs: map[string]bool{"home": true}}
	got, err := seedPagesInto(context.Background(), store)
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
	if err := seedPagesLocal(t.TempDir()); err != nil {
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
	err := seedPagesLocal(t.TempDir())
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
