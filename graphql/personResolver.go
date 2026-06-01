package graphql

import (
	"context"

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
		personId:  personId,
		email:     person.Email,
		firstName: person.FirstName,
		lastName:  person.LastName,
	}, nil
}

func (r *Resolver) Persons(ctx context.Context) (*[]*personDetailResolver, error) {
	functionName := "Persons"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	//userId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	persons, err := model.PersonsGetAll(c.Ctx)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	resolvers := make([]*personDetailResolver, len(persons))
	for i, person := range persons {
		resolvers[i] = &personDetailResolver{
			c:         c,
			personId:  person.Id,
			email:     person.Email,
			firstName: person.FirstName,
			lastName:  person.LastName,
		}
	}

	return &resolvers, nil
}

type personDetailResolver struct {
	c         service.ContextDetail
	personId  string
	codeId    string
	email     string
	firstName string
	lastName  string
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
