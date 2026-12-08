package model

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/geoct826/govig/internal/dstest"

	"google.golang.org/appengine/v2/datastore"
)

func TestSitePageSlugFromPath(t *testing.T) {
	if got := SitePageSlugFromPath("/"); got != "home" {
		t.Fatalf("home: %q", got)
	}
	if got := SitePageSlugFromPath("/get-started"); got != "get-started" {
		t.Fatalf("segment: %q", got)
	}
	if got := SitePageSlugFromPath("/a/b"); got != "" {
		t.Fatalf("nested: %q", got)
	}
}

func TestValidSitePageSlug(t *testing.T) {
	if !ValidSitePageSlug("home") || !ValidSitePageSlug("get-started") {
		t.Fatal("expected valid")
	}
	if ValidSitePageSlug("Home") || ValidSitePageSlug("a/b") || ValidSitePageSlug("") {
		t.Fatal("expected invalid")
	}
}

func TestReservedSitePageSlug(t *testing.T) {
	for _, slug := range []string{
		"govig", "govig-tools", "admin", "account", "admin-tools", "account-settings",
		"graphql", "tasks", "assets", "app", "index", "404", "graphql-playground", "tasks-queue", "assets-cdn",
	} {
		if !ReservedSitePageSlug(slug) {
			t.Fatalf("expected reserved %q", slug)
		}
		err := PrepareSitePage(&SitePage{Slug: slug, Title: "X"})
		if err == nil || !strings.Contains(err.Error(), "reserved") {
			t.Fatalf("%q: %v", slug, err)
		}
	}
	if ReservedSitePageSlug("home") || ReservedSitePageSlug("get-started") {
		t.Fatal("home and get-started must not be reserved")
	}
}

func TestSitePageSaveAndGetBySlug(t *testing.T) {
	ctx := dstest.Context(t)

	page := &SitePage{
		Slug: "home", Title: "Govig", Lead: "lead", SortOrder: 0, Published: true, Nav: true,
	}
	if err := SitePageSave(ctx, page); err != nil {
		t.Fatal(err)
	}
	got, err := SitePageGetBySlug(ctx, "home")
	if err != nil || got.Title != "Govig" || got.Id != "home" {
		t.Fatalf("%v %#v", err, got)
	}
	clash := &SitePage{Id: "other", Slug: "home", Title: "X"}
	if err := SitePageSave(ctx, clash); err == nil {
		t.Fatal("expected slug clash")
	}
}

func TestSitePageDeleteBlockedByBlocks(t *testing.T) {
	ctx := dstest.Context(t)

	if err := SitePageSave(ctx, &SitePage{Slug: "home", Title: "Govig"}); err != nil {
		t.Fatal(err)
	}
	props, _ := json.Marshal(MarkdownBlockProps{Body: "# Hi"})
	if err := SiteBlockSave(ctx, &SiteBlock{
		PageId: "home", Kind: BlockMarkdown, SortOrder: 0, Published: true, PropsJSON: string(props),
	}); err != nil {
		t.Fatal(err)
	}
	if err := SitePageDelete(ctx, "home"); err == nil {
		t.Fatal("expected delete guard")
	}
}

func TestValidateSiteBlockProps(t *testing.T) {
	if err := ValidateSiteBlockProps(BlockHero, `{"headline":"H"}`); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSiteBlockProps(BlockCTA, `{"title":"T","label":"Go","href":"/x"}`); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSiteBlockProps(BlockMarkdown, `{"body":""}`); err == nil {
		t.Fatal("empty markdown")
	}
	if err := ValidateSiteBlockProps(BlockHero, `{}`); err == nil {
		t.Fatal("empty hero")
	}
}

func TestSitePageGetMissing(t *testing.T) {
	ctx := dstest.Context(t)
	_, err := SitePageGetBySlug(ctx, "missing")
	if !errors.Is(err, datastore.ErrNoSuchEntity) {
		t.Fatalf("%v", err)
	}
}

func TestSitePagesNavAndPage(t *testing.T) {
	ctx := dstest.Context(t)
	if err := SitePageSave(ctx, &SitePage{
		Slug: "alpha", Title: "Alpha", SortOrder: 20, Published: true, Nav: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := SitePageSave(ctx, &SitePage{
		Slug: "beta", Title: "Beta", SortOrder: 10, Published: true, Nav: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := SitePageSave(ctx, &SitePage{
		Slug: "hidden", Title: "Hidden", SortOrder: 5, Published: true, Nav: false,
	}); err != nil {
		t.Fatal(err)
	}
	if err := SitePageSave(ctx, &SitePage{
		Slug: "draft", Title: "Draft", SortOrder: 1, Published: false, Nav: true,
	}); err != nil {
		t.Fatal(err)
	}

	nav, err := SitePagesNav(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(nav) != 2 || nav[0].Slug != "beta" || nav[1].Slug != "alpha" {
		t.Fatalf("nav: %+v", nav)
	}

	items, next, err := SitePagesPage(ctx, 10, "")
	if err != nil || next != "" || len(items) < 4 {
		t.Fatalf("page: n=%d next=%q err=%v", len(items), next, err)
	}
}

func TestSiteBlocksPageGetDelete(t *testing.T) {
	ctx := dstest.Context(t)
	if err := SitePageSave(ctx, &SitePage{Slug: "blocks", Title: "Blocks"}); err != nil {
		t.Fatal(err)
	}
	pub, _ := json.Marshal(MarkdownBlockProps{Body: "published"})
	draft, _ := json.Marshal(MarkdownBlockProps{Body: "draft"})
	if err := SiteBlockSave(ctx, &SiteBlock{
		PageId: "blocks", Kind: BlockMarkdown, SortOrder: 1, Published: true, PropsJSON: string(pub),
	}); err != nil {
		t.Fatal(err)
	}
	draftBlock := &SiteBlock{
		PageId: "blocks", Kind: BlockMarkdown, SortOrder: 2, Published: false, PropsJSON: string(draft),
	}
	if err := SiteBlockSave(ctx, draftBlock); err != nil {
		t.Fatal(err)
	}

	onlyPub, _, err := SiteBlocksPage(ctx, "blocks", 10, "", true)
	if err != nil || len(onlyPub) != 1 || onlyPub[0].PropsJSON != string(pub) {
		t.Fatalf("publishedOnly: %+v %v", onlyPub, err)
	}
	all, _, err := SiteBlocksPage(ctx, "blocks", 10, "", false)
	if err != nil || len(all) != 2 {
		t.Fatalf("all: %+v %v", all, err)
	}

	got, err := SiteBlockGet(ctx, draftBlock.Id)
	if err != nil || got.Id != draftBlock.Id {
		t.Fatalf("get: %+v %v", got, err)
	}
	if err := SiteBlockDelete(ctx, draftBlock.Id); err != nil {
		t.Fatal(err)
	}
	if _, err := SiteBlockGet(ctx, draftBlock.Id); !errors.Is(err, datastore.ErrNoSuchEntity) {
		t.Fatalf("after delete: %v", err)
	}
	if err := SiteBlockDelete(ctx, onlyPub[0].Id); err != nil {
		t.Fatal(err)
	}
	if err := SitePageDelete(ctx, "blocks"); err != nil {
		t.Fatal(err)
	}
}
