package graphql

import (
	"context"
	"time"

	"backend/service"
)

func (r *Resolver) Health(ctx context.Context) *healthDetailResolver {
	functionName := "Health"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	return &healthDetailResolver{
		status: "ok",
		time:   time.Now().Format(time.RFC3339),
	}
}

type healthDetailResolver struct {
	status string
	time   string
}

func (r *healthDetailResolver) Status() string {
	return r.status
}

func (r *healthDetailResolver) Time() string {
	return r.time
}
