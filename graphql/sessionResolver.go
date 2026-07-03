package graphql

import (
	"backend/helper"
	"backend/model"
	"backend/service"
	"context"
	"strings"
)

func (r *Resolver) Session(ctx context.Context) *sessionDetailResolver {
	functionName := "Session"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	userId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	return &sessionDetailResolver{
		c:            c,
		userId:       userId,
		accessToken:  "",
		refreshToken: "",
	}
}

type sessionDetailResolver struct {
	c            service.ContextDetail
	userId       string
	accessToken  string
	refreshToken string
}

func (r *sessionDetailResolver) UserId() string {
	return r.userId
}

func (r *sessionDetailResolver) AccessToken() string {
	return r.accessToken
}

func (r *sessionDetailResolver) RefreshToken() string {
	return r.refreshToken
}

func (r *sessionDetailResolver) Scopes() []*scopeDetailResolver {

	service.Logger(&r.c, "scope entered")

	scopes, err := model.ScopesGetFromUserId(r.c.Ctx, r.userId)
	if err != nil {
		service.Logger(&r.c, err.Error())
		return nil
	}

	resolvers := make([]*scopeDetailResolver, len(scopes))
	for i, scope := range scopes {
		resolvers[i] = &scopeDetailResolver{
			model:      strings.Split(scope, ":")[0],
			permission: helper.Atoi32(strings.Split(scope, ":")[1]),
		}
	}

	return resolvers
}
