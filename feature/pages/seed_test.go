package pages

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
	"google.golang.org/appengine/v2/datastore"
)

func TestMain(m *testing.M) {
	os.Exit(dstest.Main(m))
}

func TestSeedPagesSkipsExistingSlug(t *testing.T) {
	ctx := dstest.Context(t)
	first, err := SeedPages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if first.Inserted == 0 {
		t.Fatalf("expected inserts: %+v", first)
	}
	second, err := SeedPages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if second.Inserted != 0 || second.Skipped == 0 {
		t.Fatalf("second run: %+v", second)
	}
	page, err := model.SitePageGetBySlug(ctx, "home")
	if err != nil || !page.Published {
		t.Fatalf("home: %+v %v", page, err)
	}
}

func TestSeedPagesOverwriteReplacesPageAndBlocks(t *testing.T) {
	ctx := dstest.Context(t)
	if _, err := SeedPages(ctx); err != nil {
		t.Fatal(err)
	}
	page, err := model.SitePageGetBySlug(ctx, "home")
	if err != nil {
		t.Fatal(err)
	}
	page.Title = "Old title"
	if err := model.SitePageSave(ctx, page); err != nil {
		t.Fatal(err)
	}
	extra := &model.SiteBlock{
		PageId: page.Id, Kind: model.BlockMarkdown, SortOrder: 99, Published: true,
		PropsJSON: `{"body":"extra block"}`,
	}
	if err := model.SiteBlockSave(ctx, extra); err != nil {
		t.Fatal(err)
	}
	got, err := SeedPagesOverwrite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Inserted != 0 || got.Skipped != 0 || got.Updated == 0 {
		t.Fatalf("overwrite: %+v", got)
	}
	page, err = model.SitePageGetBySlug(ctx, "home")
	if err != nil || page.Title != "Govig" {
		t.Fatalf("home title: %+v %v", page, err)
	}
	blocks, _, err := model.SiteBlocksPage(ctx, page.Id, 100, "", false)
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, fixture := range seedPages() {
		if fixture.Page.Slug == "home" {
			want = len(fixture.Blocks)
		}
	}
	if len(blocks) != want {
		t.Fatalf("home blocks: got %d want %d", len(blocks), want)
	}
	for _, block := range blocks {
		if strings.Contains(block.PropsJSON, "extra block") {
			t.Fatalf("old block kept: %s", block.PropsJSON)
		}
	}
}

func TestSeedPageCanRetryAfterInvalidBlock(t *testing.T) {
	ctx := dstest.Context(t)
	page := seedPages()[0]
	page.Blocks[1].PropsJSON = ""
	result := &SeedResult{}
	if err := seedOnePage(ctx, page, result, false); err == nil {
		t.Fatal("expected invalid block to fail the seed")
	}
	if _, err := model.SitePageGetBySlug(ctx, page.Page.Slug); !errors.Is(err, datastore.ErrNoSuchEntity) {
		t.Fatalf("partial page after failure: %v", err)
	}
	if count, err := model.SiteBlockCountForPage(ctx, page.Page.Id); err != nil || count != 0 {
		t.Fatalf("partial blocks after failure: %d, %v", count, err)
	}
	page = seedPages()[0]
	if err := seedOnePage(ctx, page, result, false); err != nil || result.Inserted != 1+len(page.Blocks) {
		t.Fatalf("retry: %+v, %v", result, err)
	}
}
