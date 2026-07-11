package graphql

import (
	"context"
	"strings"
	"errors"

	"backend/helper"
	"backend/model"
	"backend/service"
)

func (r *Resolver) Person(ctx context.Context) (*personDetailResolver, error) {
	functionName := "User"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	userId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	service.Logger(&c, "user id: "+userId)

	if userId == "" {	
		return nil, errors.New("invalid token")
	}

	personId, err := model.UserGetPersonIdFromUserId(c.Ctx, userId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	person, err := model.PersonGet(c.Ctx, personId)

	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	return &personDetailResolver{
		c:         c,
		userId:    userId,
		personId:  personId,
		email:     person.Email,
		firstName: person.FirstName,
		lastName:  person.LastName,
		currentUserId: userId,
	}, nil
}

func (r *Resolver) Persons(ctx context.Context) (*[]*personDetailResolver, error) {
	functionName := "Persons"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	currentUserId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	permission, err := model.ScopeGetFromUserId(c.Ctx, "person", currentUserId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	if permission < 1 {
		service.Logger(&c, "action not allowed")
		err := errors.New("action not allowed")
		return nil, err
	}

	persons, err := model.PersonsGetAll(c.Ctx)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	resolvers := make([]*personDetailResolver, len(persons))
	for i, person := range persons {

		user, err := model.UserGetUserNameFromPersonId(c.Ctx, person.Id)
		if err != nil {
			service.Logger(&c, err.Error())
			return nil, err
		}
		userId := ""
		if user != nil {
			userId = user.UserId
		}
		resolvers[i] = &personDetailResolver{
			c:         c,
			personId:  person.Id,
			email:     person.Email,
			firstName: person.FirstName,
			lastName:  person.LastName,
			userId:    userId,
			currentUserId: currentUserId,
		}
	}

	return &resolvers, nil
}

type personDetailResolver struct {
	c            service.ContextDetail
	currentUserId string
	userId       string
	personId     string
	codeId       string
	email        string
	firstName    string
	lastName     string
	sessionCount int
	scopes       []*scopeDetailResolver
}

func (r *personDetailResolver) Email() string {
	return r.email
}

func (r *personDetailResolver) FirstName() string {
	return r.firstName
}

func (r *personDetailResolver) LastName() string {
	return r.lastName
}

func (r *personDetailResolver) CodeId() *string {
	if r.codeId == "" {
		return nil
	}
	return &r.codeId
}

func (r *personDetailResolver) UserName() *string {
	user, err := model.UserGetUserNameFromPersonId(r.c.Ctx, r.personId)
	if err != nil {
		service.Logger(&r.c, err.Error())
		return nil
	}

	if user == nil {
		return nil
	}

	return &user.UserName
}

func (r *personDetailResolver) UserId() *string {
	if r.userId == "" {
		return nil
	}
	return &r.userId
}

func (r *personDetailResolver) SessionCount() int32 {
	if r.currentUserId != r.userId {
		permission, err := model.ScopeGetFromUserId(r.c.Ctx, "session", r.currentUserId)
		if err != nil {
			service.Logger(&r.c, err.Error())
			return 0
		}
		if permission < 1 {
			service.Logger(&r.c, "session count not allowed")
			return 0
		}
	}

	sessionCount, err := model.SessionCountByUserId(r.c.Ctx, r.userId)
	if err != nil {
		service.Logger(&r.c, err.Error())
		return 0
	}
	return int32(sessionCount)
}

func (r *personDetailResolver) Scopes() []*scopeDetailResolver {
	if r.currentUserId != r.userId {
		permission, err := model.ScopeGetFromUserId(r.c.Ctx, "scope", r.currentUserId)
		if err != nil {
			service.Logger(&r.c, err.Error())
			return nil
		}
		if permission < 1 {
			service.Logger(&r.c, "scopes not allowed")
			return nil
		}
	}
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
