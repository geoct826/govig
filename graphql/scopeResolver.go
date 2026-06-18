package graphql

import (
	"backend/helper"
	"backend/model"
	"backend/service"
	"context"
	"strings"
)

func (r *Resolver) Scope(ctx context.Context) ([]*scopeDetailResolver, error) {
	functionName := "Scope"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	userId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	scopes, err := model.ScopesGetFromUserId(c.Ctx, userId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	resolvers := make([]*scopeDetailResolver, len(scopes))
	for i, scope := range scopes {
		resolvers[i] = &scopeDetailResolver{
			model:      strings.Split(scope, ":")[0],
			permission: helper.Atoi32(strings.Split(scope, ":")[1]),
		}
	}

	return resolvers, nil
}

type scopeDetailResolver struct {
	userId     string
	model      string
	permission int32
}

func (r *scopeDetailResolver) UserId() string {
	return r.userId
}

func (r *scopeDetailResolver) Model() string {
	return r.model
}

func (r *scopeDetailResolver) Permission() int32 {
	return r.permission
}
