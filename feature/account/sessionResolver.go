package account

import (
	"context"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

func (r *Resolver) Session(ctx context.Context) *sessionDetailResolver {
	c := newContext(ctx, "Session")
	userId := service.GetUserId(ctx)

	service.Logger(&c, "entered")

	return &sessionDetailResolver{
		c:           c,
		userId:      userId,
		accessToken: "",
	}
}

type sessionDetailResolver struct {
	c           service.ContextDetail
	userId      string
	accessToken string
}

func (r *sessionDetailResolver) UserId() string {
	return r.userId
}

func (r *sessionDetailResolver) AccessToken() string {
	return r.accessToken
}

func (r *sessionDetailResolver) Scopes() []*scopeDetailResolver {

	service.Logger(&r.c, "scope entered")

	scopes, err := model.ScopesGetFromUserId(r.c.Ctx, r.userId)
	if err != nil {
		service.Event(&r.c, "ERROR", "app.error", err.Error())
		return nil
	}
	return scopeDetails(scopes)
}
