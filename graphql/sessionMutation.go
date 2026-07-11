package graphql

import (
	"context"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"time"

	passwordvalidator "github.com/wagslane/go-password-validator"

	"backend/model"
	"backend/service"
)

type SessionInput struct {
	UserName string
	Password string
	Code     *string `json:"code,omitempty"`
	CodeId   *string `json:"codeId,omitempty"`
}

func (r *Resolver) SessionCreate(ctx context.Context, args struct {
	Input SessionInput
}) (*sessionDetailResolver, error) {
	functionName := "Session Create"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	if args.Input.Code == nil {
		service.Logger(&c, "code not found")
		err := errors.New("code not found")
		return nil, err
	}

	if args.Input.CodeId == nil {
		service.Logger(&c, "codeId not found")
		err := errors.New("error. please try again")
		return nil, err
	}

	service.Logger(&c, "verifying code: "+*args.Input.CodeId+"/"+*args.Input.Code)

	personId, err := model.EmailVerificationCheck(c.Ctx, *args.Input.CodeId, *args.Input.Code)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, errors.New("invalid code")
	}

	service.Logger(&c, "code verified")

	user, err := model.UserGetUserNameFromPersonId(c.Ctx, personId)

	userId := ""
	if user != nil {
		if user.UserName != args.Input.UserName {
			service.Logger(&c, "username mismatch")
			return nil, errors.New("UserName is incorrect")
		}
		parts := strings.Split(user.Id, "-")
		userId = parts[0]

	} else {

		isUserNameValid := regexp.MustCompile("^[a-zA-Z0-9_.]{8,}$")

		if !isUserNameValid.MatchString(args.Input.UserName) {
			service.Logger(&c, "username is not valid")
			err := errors.New("username must be at least 8 characters and contain only letters, numbers, and underscores")
			return nil, err
		}

		service.Logger(&c, "checking if username exist")

		userId, err = model.UserGetIdFromUserName(c.Ctx, args.Input.UserName)
		if err != nil {
			service.Logger(&c, err.Error())
			return nil, err
		}

		if userId != "" {
			service.Logger(&c, "username exists")
			err := errors.New("username already exists")
			return nil, err
		}

		user = &model.User{
			Id:       userId,
			UserName: args.Input.UserName,
			PersonId: personId,
		}

		service.Logger(&c, "creating user record")
		userId, err = model.UserNameSave(c.Ctx, args.Input.UserName, personId)
		if err != nil {
			service.Logger(&c, err.Error())
			return nil, err
		}
		service.Logger(&c, "created user id: "+userId)
	}

	err = passwordvalidator.Validate(args.Input.Password, 60)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	service.Logger(&c, "creating challenge record for user id: "+userId)
	_, err = model.ShibbolethSave(c.Ctx, userId, args.Input.Password)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}
	sessionToken, sessionId, expiresAt, err := model.SessionSave(c.Ctx, userId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	accessToken, err := service.AccessJWT(userId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	refreshToken, err := service.RefreshJWT(userId, sessionId, sessionToken, expiresAt)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	err = model.EmailVerificationDelete(c.Ctx, personId)
	if err != nil {
		service.Logger(&c, err.Error())
	}

	return &sessionDetailResolver{c: c, userId: userId, accessToken: accessToken, refreshToken: refreshToken}, nil
}

func (r *Resolver) SessionLogin(ctx context.Context, args struct {
	Input SessionInput
}) (*sessionDetailResolver, error) {
	functionName := "Session Login"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	user := &model.User{
		Id:       "",
		UserName: args.Input.UserName,
	}

	service.Logger(&c, "checking if username exist: "+user.UserName)
	var err error
	user.Id, err = model.UserGetIdFromUserName(c.Ctx, user.UserName)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	if user.Id == "" {
		service.Logger(&c, "username not found")
		err := errors.New("username/password not found")
		return nil, err
	}

	service.Logger(&c, "checking challenge for user id: "+user.Id)

	checkIfValid, err := model.ShibbolethCheck(c.Ctx, user.Id, args.Input.Password)
	if err != nil {
		service.Logger(&c, "shibboleth check error: "+err.Error())
		return nil, err
	}
	if !checkIfValid {
		service.Logger(&c, "password incorrect")
		err := errors.New("username/password not found")
		return nil, err
	} else {
		service.Logger(&c, "logged in user id: "+user.Id)
	}

	service.Logger(&c, "creating session")
	sessionToken, sessionId, expiresAt, err := model.SessionSave(c.Ctx, user.Id)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	service.Logger(&c, "creating access token")
	accessToken, err := service.AccessJWT(user.Id)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	service.Logger(&c, "creating refresh token")
	refreshToken, err := service.RefreshJWT(user.Id, sessionId, sessionToken, expiresAt)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	return &sessionDetailResolver{c: c, userId: user.Id, accessToken: accessToken, refreshToken: refreshToken}, nil
}

func (r *Resolver) SessionRefresh(ctx context.Context, args struct{ Action string }) (*sessionDetailResolver, error) {
	functionName := "Session Refresh"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)
	refreshToken := service.GetRefreshToken(ctx)
	sessionId := service.GetSessionID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	decodeSessionKey, err := base64.StdEncoding.DecodeString(sessionId)
	if err != nil {
		return nil, errors.New("invalid session key")
	}

	parts := strings.Split(string(decodeSessionKey), "/")

	userId := parts[0]
	generatedTime, err := time.Parse(time.RFC3339, parts[1])
	if err != nil {
		service.Logger(&c, err.Error())
		return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
	}

	if userId == "" {
		service.Logger(&c, "user id not found")
		return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
	} else {
		service.Logger(&c, args.Action+" user id: "+string(userId))
	}

	err = model.SessionCheck(c.Ctx, sessionId, refreshToken)

	if err != nil {
		service.Logger(&c, err.Error())
		err = model.SessionDelete(c.Ctx, sessionId)
		if err != nil {
			service.Logger(&c, err.Error())
		}
		return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
	}

	if args.Action == "refresh" {
		service.Logger(&c, "updating session")
		newSessionToken, expiresAt, err := model.SessionUpdate(c.Ctx, userId, generatedTime, sessionId)
		if err != nil {
			service.Logger(&c, err.Error())
			return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
		}
		accessToken, err := service.AccessJWT(userId)
		if err != nil {
			service.Logger(&c, err.Error())
			return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
		}

		newRefreshToken, err := service.RefreshJWT(userId, sessionId, newSessionToken, expiresAt)
		if err != nil {
			service.Logger(&c, err.Error())
			return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
		}

		return &sessionDetailResolver{c: c, userId: userId, accessToken: accessToken, refreshToken: newRefreshToken}, nil
	} else {
		service.Logger(&c, "removing session")
		err = model.SessionDelete(c.Ctx, sessionId)
		if err != nil {
			service.Logger(&c, err.Error())
			return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
		}

		return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
	}

}

func (r *Resolver) SessionsDelete(ctx context.Context, args struct {UserId string}) (bool, error) {
	functionName := "Sessions Delete By User Id"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	service.Logger(&c, "deleting sessions for user id: "+args.UserId)

	err := model.SessionsDeleteByUserId(c.Ctx, args.UserId)
	if err != nil {
		service.Logger(&c, err.Error())
		return false, err
	}		

	return true, nil
}