package graphql

import (
	"context"

	doublebass "backend/model/doubleBass"
	"backend/service"
)

type DoubleBassInstrumentInput struct {
	Slug string
	Name string
}

func (r *Resolver) DoubleBassInstrumentUpsert(ctx context.Context, args struct {
	Input DoubleBassInstrumentInput
}) (*doubleBassInstrumentDetailResolver, error) {
	functionName := "DoubleBassInstrumentUpsert"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	instrument := &doublebass.Instrument{
		Slug: args.Input.Slug,
		Name: args.Input.Name,
	}

	_, err := doublebass.InstrumentSave(c.Ctx, instrument)

	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	service.Logger(&c, "created instrument with slug: "+instrument.Slug)

	return &doubleBassInstrumentDetailResolver{
		slug: instrument.Slug,
		name: instrument.Name,
	}, nil
}
