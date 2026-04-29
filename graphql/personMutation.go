package graphql

import (
	"context"
	"errors"
	"time"

	"backend/helper"
	"backend/model"
	"backend/service"
)

type PersonInput struct {
	Email     string
	FirstName string
	LastName  string
}

func (r *Resolver) PersonCreate(ctx context.Context, args struct {
	Input PersonInput
}) (*personDetailResolver, error) {
	functionName := "User Update"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	userId := service.GetUserId(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	if userId != "" {
		service.Logger(&c, "person already logged in")
		err := errors.New("person already logged in")
		return nil, err
	}

	personId, err := model.PersonEmailCheck(c.Ctx, args.Input.Email)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	if personId != "" {
		userExists, err := model.UserPersonIdCheck(c.Ctx, personId)
		if err != nil {
			service.Logger(&c, err.Error())
			return nil, err
		}

		if userExists {
			service.Logger(&c, "email already registered")
			err := errors.New("email already registered")
			return nil, err
		}

		service.Logger(&c, "email exists but not registered")
		err = model.EmailVerificationDelete(c.Ctx, personId)
		if err != nil {
			service.Logger(&c, err.Error())
		}
	}

	id := helper.FNVHash(args.Input.Email)

	person := &model.Person{
		Id:          id,
		Email:       args.Input.Email,
		FirstName:   args.Input.FirstName,
		LastName:    args.Input.LastName,
		Validated:   false,
		CreatedTime: time.Now().Format(time.RFC3339),
		UpdatedTime: "",
	}

	err = model.PersonSave(c.Ctx, person)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	codeId, verificationCode, err := model.EmailVerificationCreate(c.Ctx, person.Id)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}
	service.Logger(&c, "sending email verification code to "+person.Email)
	err = helper.EmailSender(person.Email, "Email Verification", "Your email verification code is: "+verificationCode)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	return &personDetailResolver{
		codeId:    codeId,
		email:     person.Email,
		firstName: person.FirstName,
		lastName:  person.LastName,
	}, nil
}
