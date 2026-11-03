package account

import (
	"context"
	"errors"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

type ScopeInput struct {
	UserId     string
	Model      string
	Permission int32
}

func (r *Resolver) ScopeCreate(ctx context.Context, args struct {
	Input ScopeInput
}) (*scopeDetailResolver, error) {
	c := newContext(ctx, "Scope Create")
	currentUserId := service.GetUserId(ctx)

	service.Logger(&c, "entered")

	if err := require(c, currentUserId, "scope", model.PermAdmin); err != nil {
		return nil, err
	}

	if args.Input.UserId == "" {
		return nil, service.Fail(&c, "WARNING", EventInputInvalid, "user id not found")
	}

	if args.Input.Model == "" {
		return nil, service.Fail(&c, "WARNING", EventInputInvalid, "model not found")
	}

	err := model.ScopeSave(c.Ctx, args.Input.UserId, args.Input.Model, args.Input.Permission)
	if errors.Is(err, model.ErrUnknownScopeModel) || errors.Is(err, model.ErrInvalidScopePermission) {
		return nil, service.Fail(&c, "WARNING", EventInputInvalid, err.Error())
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.Logger(&c, "scope "+args.Input.Model+" for user id: "+args.Input.UserId)

	return &scopeDetailResolver{
		userId:     args.Input.UserId,
		model:      args.Input.Model,
		permission: args.Input.Permission,
	}, nil
}
