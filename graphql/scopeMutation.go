package graphql

import (
	"context"
	"errors"

	"backend/model"
	"backend/service"
)

type ScopeInput struct {
	UserId     string
	Model      string
	Permission int32
}

func (r *Resolver) ScopeCreate(ctx context.Context, args struct {
	Input ScopeInput
}) (*scopeDetailResolver, error) {
	functionName := "Scope Create"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	currentUserId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	permission, err := model.ScopeGetFromUserId(c.Ctx, "scope", currentUserId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	if permission < 3 {
		service.Logger(&c, "action not allowed")
		err := errors.New("action not allowed")
		return nil, err
	}

	if args.Input.UserId == "" {
		service.Logger(&c, "user id not found")
		err := errors.New("user id not found")
		return nil, err
	}

	if args.Input.Model == "" {
		service.Logger(&c, "model not found")
		err := errors.New("model not found")
		return nil, err
	}

	err = model.ScopeSave(c.Ctx, args.Input.UserId, args.Input.Model, args.Input.Permission)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	return &scopeDetailResolver{
		userId:     args.Input.UserId,
		model:      args.Input.Model,
		permission: args.Input.Permission,
	}, nil
}
