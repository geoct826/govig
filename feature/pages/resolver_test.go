package pages

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
	"github.com/geoct826/govig/variables"
)

func resolverCtx(t *testing.T, userId string) context.Context {
	t.Helper()
	ctx := dstest.Context(t)
	if userId != "" {
		ctx = context.WithValue(ctx, service.UserIdKey, userId)
	}
	return context.WithValue(ctx, service.ResponseWriterKey, httptest.NewRecorder())
}

func TestSitePageUnpublishedReturnsNil(t *testing.T) {
	ctx := dstest.Context(t)
	if err := model.SitePageSave(ctx, &model.SitePage{
		Slug: "draft", Title: "Draft", Lead: "x", Published: false, Nav: false,
	}); err != nil {
		t.Fatal(err)
	}
	view, err := (&Resolver{}).SitePage(ctx, struct{ Slug string }{Slug: "draft"})
	if err != nil || view != nil {
		t.Fatalf("unpublished: %+v %v", view, err)
	}
}

func TestPageCreateRequiresWrite(t *testing.T) {
	model.SetKnownScopeModels([]string{"page"})
	t.Cleanup(func() { model.SetKnownScopeModels(nil) })

	ctx := resolverCtx(t, "user-no-page-scope")
	_, err := (&Resolver{}).PageCreate(ctx, struct{ Input sitePageInput }{
		Input: sitePageInput{
			Slug: "new-page", Title: "New", Lead: "", SortOrder: 0, Published: false, Nav: false,
		},
	})
	if err == nil || !strings.Contains(err.Error(), "action not allowed") {
		t.Fatalf("no write: %v", err)
	}
}

func withPageScope(t *testing.T, userId string, perm int32) context.Context {
	t.Helper()
	model.SetKnownScopeModels([]string{"page"})
	t.Cleanup(func() { model.SetKnownScopeModels(nil) })
	base := dstest.Context(t)
	if err := model.ScopeSave(base, userId, "page", perm); err != nil {
		t.Fatal(err)
	}
	return resolverCtx(t, userId)
}

func TestPageCreateWithWrite(t *testing.T) {
	ctx := withPageScope(t, "user-page-writer", model.PermWrite)
	got, err := (&Resolver{}).PageCreate(ctx, struct{ Input sitePageInput }{
		Input: sitePageInput{
			Slug: "writable", Title: "Writable", Lead: "lead", SortOrder: 1, Published: true, Nav: true,
		},
	})
	if err != nil || got == nil || got.Slug() != "writable" {
		t.Fatalf("create: %+v %v", got, err)
	}
}

func TestSitePagePublishedReturnsBlocks(t *testing.T) {
	ctx := dstest.Context(t)
	if err := model.SitePageSave(ctx, &model.SitePage{
		Slug: "live", Title: "Live", Lead: "lead", Published: true, Nav: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.SiteBlockSave(ctx, &model.SiteBlock{
		PageId: "live", Kind: model.BlockMarkdown, SortOrder: 0, Published: true,
		PropsJSON: `{"body":"Hello"}`,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.SiteBlockSave(ctx, &model.SiteBlock{
		PageId: "live", Kind: model.BlockMarkdown, SortOrder: 1, Published: false,
		PropsJSON: `{"body":"Secret"}`,
	}); err != nil {
		t.Fatal(err)
	}
	view, err := (&Resolver{}).SitePage(ctx, struct{ Slug string }{Slug: "live"})
	if err != nil || view == nil || view.Page().Title() != "Live" {
		t.Fatalf("view: %+v %v", view, err)
	}
	if len(view.Blocks()) != 1 || view.Blocks()[0].PropsJson() != `{"body":"Hello"}` {
		t.Fatalf("blocks: %+v", view.Blocks())
	}
}

func TestSitePageReturnsPublishedBlocksBeyondFirstBatch(t *testing.T) {
	ctx := dstest.Context(t)
	page := &model.SitePage{Slug: "long-page", Title: "Long page", Published: true}
	if err := model.SitePageSave(ctx, page); err != nil {
		t.Fatal(err)
	}
	for i := 0; i <= variables.PageLimitMax+1; i++ {
		if err := model.SiteBlockSave(ctx, &model.SiteBlock{
			PageId: page.Id, Kind: model.BlockMarkdown, SortOrder: int32(i),
			Published: i != variables.PageLimitMax, PropsJSON: `{"body":"Content"}`,
		}); err != nil {
			t.Fatal(err)
		}
	}
	view, err := (&Resolver{}).SitePage(ctx, struct{ Slug string }{Slug: page.Slug})
	if err != nil {
		t.Fatal(err)
	}
	blocks := view.Blocks()
	if len(blocks) != variables.PageLimitMax+1 || int(blocks[len(blocks)-1].SortOrder()) != variables.PageLimitMax+1 {
		t.Fatalf("got %d blocks, expected %d with the final published block", len(blocks), variables.PageLimitMax+1)
	}
}

func TestSitePagesNav(t *testing.T) {
	ctx := dstest.Context(t)
	if err := model.SitePageSave(ctx, &model.SitePage{
		Slug: "home", Title: "Govig", SortOrder: 0, Published: true, Nav: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.SitePageSave(ctx, &model.SitePage{
		Slug: "get-started", Title: "Get started", SortOrder: 10, Published: true, Nav: true,
	}); err != nil {
		t.Fatal(err)
	}
	nav, err := (&Resolver{}).SitePagesNav(ctx)
	if err != nil || len(nav) != 2 {
		t.Fatalf("nav: %+v %v", nav, err)
	}
	if nav[0].Path() != "/" || nav[1].Path() != "/get-started" {
		t.Fatalf("paths: %q %q", nav[0].Path(), nav[1].Path())
	}
}

func TestPagesAndPageBlocksRequireWrite(t *testing.T) {
	model.SetKnownScopeModels([]string{"page"})
	t.Cleanup(func() { model.SetKnownScopeModels(nil) })
	ctx := resolverCtx(t, "user-no-scope")
	_, err := (&Resolver{}).Pages(ctx, struct {
		Limit  *int32
		Cursor *string
	}{})
	if err == nil || !strings.Contains(err.Error(), "action not allowed") {
		t.Fatalf("pages: %v", err)
	}
	_, err = (&Resolver{}).PageBlocks(ctx, struct {
		PageId      string
		Limit       *int32
		Cursor      *string
		Unpublished *bool
	}{PageId: "x"})
	if err == nil || !strings.Contains(err.Error(), "action not allowed") {
		t.Fatalf("blocks: %v", err)
	}
}

func TestPagesPageBlocksUpdateDelete(t *testing.T) {
	ctx := withPageScope(t, "user-page-editor", model.PermAdmin)
	r := &Resolver{}

	page, err := r.PageCreate(ctx, struct{ Input sitePageInput }{
		Input: sitePageInput{
			Slug: "edit-me", Title: "Edit me", Lead: "old", SortOrder: 3, Published: true, Nav: true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := r.PageUpdate(ctx, struct {
		Id    string
		Input sitePageInput
	}{
		Id: page.Id(),
		Input: sitePageInput{
			Slug: "edit-me", Title: "Edited", Lead: "new", SortOrder: 3, Published: true, Nav: false,
		},
	})
	if err != nil || updated.Title() != "Edited" || updated.Nav() {
		t.Fatalf("update: %+v %v", updated, err)
	}

	block, err := r.BlockCreate(ctx, struct{ Input siteBlockInput }{
		Input: siteBlockInput{
			PageId: page.Id(), Kind: "MARKDOWN", SortOrder: 0, Published: true,
			PropsJson: `{"body":"Body"}`,
		},
	})
	if err != nil || block.Kind() != "MARKDOWN" {
		t.Fatalf("block create: %+v %v", block, err)
	}

	block, err = r.BlockUpdate(ctx, struct {
		Id    string
		Input siteBlockInput
	}{
		Id: block.Id(),
		Input: siteBlockInput{
			PageId: page.Id(), Kind: "HERO", SortOrder: 0, Published: true,
			PropsJson: `{"headline":"H","tagline":"T"}`,
		},
	})
	if err != nil || block.Kind() != "HERO" {
		t.Fatalf("block update: %+v %v", block, err)
	}

	list, err := r.Pages(ctx, struct {
		Limit  *int32
		Cursor *string
	}{})
	if err != nil || len(list.Items()) == 0 {
		t.Fatalf("pages: %+v %v", list, err)
	}
	unpublished := true
	blocks, err := r.PageBlocks(ctx, struct {
		PageId      string
		Limit       *int32
		Cursor      *string
		Unpublished *bool
	}{PageId: page.Id(), Unpublished: &unpublished})
	if err != nil || len(blocks.Items()) != 1 {
		t.Fatalf("pageBlocks: %+v %v", blocks, err)
	}

	ok, err := r.BlockDelete(ctx, struct{ Id string }{Id: block.Id()})
	if err != nil || !ok {
		t.Fatalf("block delete: %v %v", ok, err)
	}
	ok, err = r.PageDelete(ctx, struct{ Id string }{Id: page.Id()})
	if err != nil || !ok {
		t.Fatalf("page delete: %v %v", ok, err)
	}
}

func TestPageDeleteRequiresAdmin(t *testing.T) {
	ctx := withPageScope(t, "user-page-write-only", model.PermWrite)
	r := &Resolver{}
	page, err := r.PageCreate(ctx, struct{ Input sitePageInput }{
		Input: sitePageInput{Slug: "keep", Title: "Keep", Published: false},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.PageDelete(ctx, struct{ Id string }{Id: page.Id()})
	if err == nil || !strings.Contains(err.Error(), "action not allowed") {
		t.Fatalf("delete without admin: %v", err)
	}
}
