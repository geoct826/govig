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
	//currentUserId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	if args.Input.UserId == "" {
		service.Logger(&c, "user not logged in")
		err := errors.New("user not logged in")
		return nil, err
	}

	if args.Input.Model == "" {
		service.Logger(&c, "model not found")
		err := errors.New("model not found")
		return nil, err
	}

	err := model.ScopeSave(c.Ctx, args.Input.UserId, args.Input.Model, args.Input.Permission)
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
