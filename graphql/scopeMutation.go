package graphql

import (
	"context"
	"errors"

	"backend/model"
	"backend/service"
)

type ScopeInput struct {
	Model      string
	Permission string
}

func (r *Resolver) ScopeCreate(ctx context.Context, args struct {
	Input ScopeInput
}) (*scopeDetailResolver, error) {
	functionName := "Scope Create"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	userId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	if userId == "" {
		service.Logger(&c, "user not logged in")
		err := errors.New("user not logged in")
		return nil, err
	}

	if args.Input.Model == "" {
		service.Logger(&c, "model not found")
		err := errors.New("model not found")
		return nil, err
	}

	if args.Input.Permission == "" {
		service.Logger(&c, "permission not found")
		err := errors.New("permission not found")
		return nil, err
	}

	err := model.ScopeSave(c.Ctx, userId, args.Input.Model, args.Input.Permission)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	return &scopeDetailResolver{
		model:      args.Input.Model,
		permission: args.Input.Permission,
	}, nil
}
