package graphql

import (
	"context"

	doublebass "backend/model/doubleBass"
	"backend/service"
)

type DoubleBassCategoryInput struct {
	Slug           string
	InstrumentSlug string
	Name           string
	Icon           string
	Color          string
}

func (r *Resolver) DoubleBassCategoryUpsert(ctx context.Context, args struct {
	Input DoubleBassCategoryInput
}) (*doubleBassCategoryDetailResolver, error) {
	functionName := "DoubleBassCategoryCreate"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	category := &doublebass.Category{
		Slug:           args.Input.Slug,
		InstrumentSlug: args.Input.InstrumentSlug,
		Name:           args.Input.Name,
		Icon:           args.Input.Icon,
		Color:          args.Input.Color,
	}

	_, err := doublebass.CategorySave(c.Ctx, category)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	service.Logger(&c, "created category with slug: "+category.Slug)

	return &doubleBassCategoryDetailResolver{
		slug:           category.Slug,
		instrumentSlug: category.InstrumentSlug,
		name:           category.Name,
		icon:           category.Icon,
		color:          category.Color,
	}, nil
}
