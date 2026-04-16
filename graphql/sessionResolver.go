package graphql

import (
	"context"

	"backend/service"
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
		userId:       userId,
		accessToken:  "",
		refreshToken: "",
	}
}

type sessionDetailResolver struct {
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
