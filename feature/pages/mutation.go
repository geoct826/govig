package pages

import (
	"context"
	"errors"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"

	"google.golang.org/appengine/v2/datastore"
)

type sitePageInput struct {
	Slug      string
	Title     string
	Lead      string
	SortOrder int32
	Published bool
	Nav       bool
}

type siteBlockInput struct {
	PageId    string
	Kind      string
	SortOrder int32
	Published bool
	PropsJson string
}

func (r *Resolver) PageCreate(ctx context.Context, args struct{ Input sitePageInput }) (*sitePageDetailResolver, error) {
	c := newContext(ctx, "Page Create")
	if err := require(c, service.GetUserId(ctx), "page", model.PermWrite); err != nil {
		return nil, err
	}
	page := &model.SitePage{
		Slug: args.Input.Slug, Title: args.Input.Title, Lead: args.Input.Lead,
		SortOrder: args.Input.SortOrder, Published: args.Input.Published, Nav: args.Input.Nav,
	}
	if err := model.SitePageSave(c.Ctx, page); err != nil {
		return nil, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	return newPageDetail(page), nil
}

func (r *Resolver) PageUpdate(ctx context.Context, args struct {
	Id    string
	Input sitePageInput
}) (*sitePageDetailResolver, error) {
	c := newContext(ctx, "Page Update")
	if err := require(c, service.GetUserId(ctx), "page", model.PermWrite); err != nil {
		return nil, err
	}
	page, err := model.SitePageGet(c.Ctx, args.Id)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil, service.Fail(&c, "WARNING", "app.invalid", "page not found")
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	page.Slug = args.Input.Slug
	page.Title = args.Input.Title
	page.Lead = args.Input.Lead
	page.SortOrder = args.Input.SortOrder
	page.Published = args.Input.Published
	page.Nav = args.Input.Nav
	if err := model.SitePageSave(c.Ctx, page); err != nil {
		return nil, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	return newPageDetail(page), nil
}

func (r *Resolver) PageDelete(ctx context.Context, args struct{ Id string }) (bool, error) {
	c := newContext(ctx, "Page Delete")
	if err := require(c, service.GetUserId(ctx), "page", model.PermAdmin); err != nil {
		return false, err
	}
	if err := model.SitePageDelete(c.Ctx, args.Id); err != nil {
		return false, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	return true, nil
}

func (r *Resolver) BlockCreate(ctx context.Context, args struct{ Input siteBlockInput }) (*siteBlockDetailResolver, error) {
	c := newContext(ctx, "Block Create")
	if err := require(c, service.GetUserId(ctx), "page", model.PermWrite); err != nil {
		return nil, err
	}
	block := &model.SiteBlock{
		PageId: args.Input.PageId, Kind: kindFromGraphQL(args.Input.Kind),
		SortOrder: args.Input.SortOrder, Published: args.Input.Published, PropsJSON: args.Input.PropsJson,
	}
	if err := model.SiteBlockSave(c.Ctx, block); err != nil {
		return nil, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	return newBlockDetail(block), nil
}

func (r *Resolver) BlockUpdate(ctx context.Context, args struct {
	Id    string
	Input siteBlockInput
}) (*siteBlockDetailResolver, error) {
	c := newContext(ctx, "Block Update")
	if err := require(c, service.GetUserId(ctx), "page", model.PermWrite); err != nil {
		return nil, err
	}
	block, err := model.SiteBlockGet(c.Ctx, args.Id)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil, service.Fail(&c, "WARNING", "app.invalid", "block not found")
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	block.PageId = args.Input.PageId
	block.Kind = kindFromGraphQL(args.Input.Kind)
	block.SortOrder = args.Input.SortOrder
	block.Published = args.Input.Published
	block.PropsJSON = args.Input.PropsJson
	if err := model.SiteBlockSave(c.Ctx, block); err != nil {
		return nil, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	return newBlockDetail(block), nil
}

func (r *Resolver) BlockDelete(ctx context.Context, args struct{ Id string }) (bool, error) {
	c := newContext(ctx, "Block Delete")
	if err := require(c, service.GetUserId(ctx), "page", model.PermWrite); err != nil {
		return false, err
	}
	if err := model.SiteBlockDelete(c.Ctx, args.Id); err != nil {
		return false, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	return true, nil
}
