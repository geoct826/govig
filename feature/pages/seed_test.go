package pages

import (
	"os"
	"testing"

	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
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
