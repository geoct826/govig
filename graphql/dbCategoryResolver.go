package graphql

import (
	doublebass "backend/model/doubleBass"
	"backend/service"
	"context"
	"errors"
)

type InstrumentSlug struct {
	Slug string
}

func (r *Resolver) DoubleBassCategories(ctx context.Context, args struct {
	Input InstrumentSlug
}) (*[]*doubleBassCategoryDetailResolver, error) {
	functionName := "DoubleBassCategories"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	service.Logger(&c, "instrument slug: "+args.Input.Slug)

	var categories []*doublebass.Category
	var err error
	switch args.Input.Slug {
	case "all":
		categories, err = doublebass.CategoryGetAll(c.Ctx)
	case "":
		service.Logger(&c, "instrument id is required")
		return nil, errors.New("instrument id is required")
	default:
		categories, err = doublebass.CategoryGetAllByInstrumentSlug(c.Ctx, args.Input.Slug)
	}

	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	resolvers := make([]*doubleBassCategoryDetailResolver, len(categories))
	for i, category := range categories {
		resolvers[i] = &doubleBassCategoryDetailResolver{
			slug:           category.Slug,
			instrumentSlug: category.InstrumentSlug,
			name:           category.Name,
			icon:           category.Icon,
			color:          category.Color,
		}
	}

	return &resolvers, nil
}

type doubleBassCategoryDetailResolver struct {
	slug           string
	instrumentSlug string
	name           string
	icon           string
	color          string
}

func (r *doubleBassCategoryDetailResolver) Slug() string {
	return r.slug
}

func (r *doubleBassCategoryDetailResolver) InstrumentSlug() string {
	return r.instrumentSlug
}

func (r *doubleBassCategoryDetailResolver) Name() string {
	return r.name
}

func (r *doubleBassCategoryDetailResolver) Icon() string {
	return r.icon
}

func (r *doubleBassCategoryDetailResolver) Color() string {
	return r.color
}
