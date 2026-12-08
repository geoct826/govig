package pages

import (
	"context"
	"errors"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
	"github.com/geoct826/govig/variables"

	"google.golang.org/appengine/v2/datastore"
)

func (r *Resolver) SitePage(ctx context.Context, args struct{ Slug string }) (*sitePageViewResolver, error) {
	c := newContext(ctx, "Site Page")
	service.Logger(&c, "entered")
	slug := model.NormalizeSitePageSlug(args.Slug)
	page, err := model.SitePageGetBySlug(c.Ctx, slug)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil, nil
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !page.Published {
		return nil, nil
	}
	out := []*siteBlockDetailResolver{}
	for cursor := ""; ; {
		blocks, next, err := model.SiteBlocksPage(c.Ctx, page.Id, variables.PageLimitMax, cursor, true)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		for _, block := range blocks {
			out = append(out, newBlockDetail(block))
		}
		if next == "" {
			break
		}
		cursor = next
	}
	return &sitePageViewResolver{page: newPageDetail(page), blocks: out}, nil
}

func (r *Resolver) PublishedSitePageSlugs(ctx context.Context) ([]string, error) {
	c := newContext(ctx, "Published Site Page Slugs")
	slugs, err := model.PublishedSitePageSlugs(c.Ctx)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return slugs, nil
}

func (r *Resolver) SitePagesNav(ctx context.Context) ([]*sitePageNavResolver, error) {
	c := newContext(ctx, "Site Pages Nav")
	rows, err := model.SitePagesNav(c.Ctx)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	out := make([]*sitePageNavResolver, len(rows))
	for i, p := range rows {
		out[i] = &sitePageNavResolver{
			slug: p.Slug, title: p.Title, path: pathForSlug(p.Slug), sortOrder: p.SortOrder,
		}
	}
	return out, nil
}

func (r *Resolver) Pages(ctx context.Context, args struct {
	Limit  *int32
	Cursor *string
}) (*sitePageListResolver, error) {
	c := newContext(ctx, "Pages")
	userId := service.GetUserId(ctx)
	if err := require(c, userId, "page", model.PermWrite); err != nil {
		return nil, err
	}
	limit := 0
	if args.Limit != nil {
		limit = int(*args.Limit)
	}
	cursor := ""
	if args.Cursor != nil {
		cursor = *args.Cursor
	}
	items, next, err := model.SitePagesPage(c.Ctx, limit, cursor)
	if errors.Is(err, model.ErrInvalidCursor) {
		return nil, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	out := make([]*sitePageDetailResolver, len(items))
	for i, p := range items {
		out[i] = newPageDetail(p)
	}
	return &sitePageListResolver{items: out, nextCursor: next}, nil
}

func (r *Resolver) PageBlocks(ctx context.Context, args struct {
	PageId      string
	Limit       *int32
	Cursor      *string
	Unpublished *bool
}) (*siteBlockPageResolver, error) {
	c := newContext(ctx, "Page Blocks")
	userId := service.GetUserId(ctx)
	if err := require(c, userId, "page", model.PermWrite); err != nil {
		return nil, err
	}
	limit := 0
	if args.Limit != nil {
		limit = int(*args.Limit)
	}
	cursor := ""
	if args.Cursor != nil {
		cursor = *args.Cursor
	}
	publishedOnly := true
	if args.Unpublished != nil && *args.Unpublished {
		publishedOnly = false
	}
	items, next, err := model.SiteBlocksPage(c.Ctx, args.PageId, limit, cursor, publishedOnly)
	if errors.Is(err, model.ErrInvalidCursor) {
		return nil, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	out := make([]*siteBlockDetailResolver, len(items))
	for i, b := range items {
		out[i] = newBlockDetail(b)
	}
	return &siteBlockPageResolver{items: out, nextCursor: next}, nil
}
