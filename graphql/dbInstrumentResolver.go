package graphql

import (
	"context"

	doublebass "backend/model/doubleBass"
	"backend/service"
)

func (r *Resolver) DoubleBassInstruments(ctx context.Context) (*[]*doubleBassInstrumentDetailResolver, error) {
	functionName := "DoubleBassInstruments"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	instruments, err := doublebass.InstrumentGetAll(c.Ctx)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	resolvers := make([]*doubleBassInstrumentDetailResolver, len(instruments))
	for i, instrument := range instruments {
		resolvers[i] = &doubleBassInstrumentDetailResolver{
			slug: instrument.Slug,
			name: instrument.Name,
		}
	}

	return &resolvers, nil
}

type doubleBassInstrumentDetailResolver struct {
	slug string
	name string
}

func (r *doubleBassInstrumentDetailResolver) Slug() string {
	return r.slug
}

func (r *doubleBassInstrumentDetailResolver) Name() string {
	return r.name
}
