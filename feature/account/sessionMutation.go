package account

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/feature/account/task"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

type SessionInput struct {
	Email    string
	Password string
}

type EmailVerifyInput struct {
	Token    string
	Password string
}

type EmailChangeVerifyInput struct {
	Token    string
	Password string
}

type InviteAcceptInput struct {
	Token     string
	FirstName string
	LastName  string
	Password  string
}

type PasswordResetInput struct {
	Token    string
	Password string
}

type PasswordChangeInput struct {
	Current  string
	Password string
	SignOut  bool
}

func (r *Resolver) SessionLogin(ctx context.Context, args struct {
	Input SessionInput
}) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Session Login")
	service.Logger(&c, "entered")

	email, err := model.NormalizeEmail(args.Input.Email)
	if err != nil {
		return nil, err
	}
	limited, err := loginLimited(ctx, c, email)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if limited {
		return nil, service.FailOpaque(&c, "WARNING", EventLoginLimited, msgLoginOpaque)
	}

	person, err := personByEmail(c, email)
	if err != nil {
		return nil, err
	}
	var user *model.User
	if person != nil {
		user, err = model.UserGetByPersonId(c.Ctx, person.Id)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
	}
	if user == nil {
		return nil, failLogin(ctx, c, email, EventEmailNotFound)
	}

	service.NoteUser(c.Ctx, user.UserId)
	service.Logger(&c, "checking challenge for user id: "+user.UserId)
	checkIfValid, err := store.ShibbolethCheck(c.Ctx, user.UserId, args.Input.Password)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, "shibboleth check error: "+err.Error())
	}
	if !checkIfValid {
		return nil, failLogin(ctx, c, email, EventPasswordIncorrect)
	}
	if !person.Validated {
		return rejectUnverified(ctx, c, person)
	}

	if err := model.RateClear(c.Ctx, store.LoginEmailAction, loginSubject(email)); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
	}
	return openSession(ctx, c, user.UserId)
}

func rejectUnverified(ctx context.Context, c service.ContextDetail, person *model.Person) (*sessionDetailResolver, error) {
	pending, err := registerStillPending(c, person)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if allowAccountMail(ctx, c, person.Email, "") {
		if pending {
			deliverText(c, person.Email, store.MailConfirmWaiting)
		} else {
			deliverText(c, person.Email, store.MailConfirmExpired)
		}
	}
	return nil, service.FailOpaque(&c, "WARNING", EventUnverified, msgLoginOpaque)
}

func failLogin(ctx context.Context, c service.ContextDetail, email, code string) error {
	if err := recordLoginFailure(ctx, c, email); err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return service.FailOpaque(&c, "WARNING", code, msgLoginOpaque)
}

func (r *Resolver) SessionRefresh(ctx context.Context, args struct{ RefreshToken *string }) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Session Refresh")
	service.Logger(&c, "entered")

	if args.RefreshToken != nil && strings.TrimSpace(*args.RefreshToken) != "" {
		var err error
		ctx, err = service.ContextWithRefreshJWT(ctx, strings.TrimSpace(*args.RefreshToken))
		if err != nil {
			service.Event(&c, "WARNING", "auth.refresh_invalid", err.Error())
			service.ClearRefreshCookie(ctx)
			return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
		}
		c.Ctx = ctx
	}

	userId, sessionId, _, err := readCookieSession(ctx, c)
	if errors.Is(err, model.ErrSessionUnavailable) {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err != nil {
		return &sessionDetailResolver{c: c, userId: "", accessToken: "", refreshToken: ""}, nil
	}
	service.Logger(&c, "refresh user id: "+userId)

	// Keep the current refresh token usable if the access grant cannot be written.
	accessToken, err := service.AccessJWT(c.Ctx, userId, sessionId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	newSessionToken, expiresAt, err := model.SessionUpdate(c.Ctx, userId, sessionId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	newRefreshToken, err := service.RefreshJWT(userId, sessionId, newSessionToken, expiresAt)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.SetRefreshCookie(ctx, newRefreshToken, expiresAt)
	return &sessionDetailResolver{c: c, userId: userId, accessToken: accessToken, refreshToken: newRefreshToken}, nil
}

func (r *Resolver) SessionDelete(ctx context.Context, args struct{ RefreshToken *string }) (bool, error) {
	c := newContext(ctx, "Session Delete")
	service.Logger(&c, "entered")

	if args.RefreshToken != nil && strings.TrimSpace(*args.RefreshToken) != "" {
		var err error
		ctx, err = service.ContextWithRefreshJWT(ctx, strings.TrimSpace(*args.RefreshToken))
		if err != nil {
			service.Event(&c, "WARNING", "auth.refresh_invalid", err.Error())
			service.ClearRefreshCookie(ctx)
			return true, nil
		}
		c.Ctx = ctx
	}

	userId, sessionId, _, err := readCookieSession(ctx, c)
	if errors.Is(err, model.ErrSessionUnavailable) {
		return false, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err != nil {
		return true, nil
	}
	service.Logger(&c, "removing session for user id: "+userId)
	if err := model.SessionDelete(c.Ctx, sessionId); err != nil {
		return false, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.ClearRefreshCookie(ctx)
	return true, nil
}

func (r *Resolver) SessionRevoke(ctx context.Context, args struct{ SessionId string }) (bool, error) {
	c := newContext(ctx, "Session Revoke")
	callerId := service.GetUserId(ctx)
	service.Logger(&c, "entered")
	if err := requireUser(c, callerId); err != nil {
		return false, err
	}
	sessionId := strings.TrimSpace(args.SessionId)
	if sessionId == "" {
		return false, service.Fail(&c, "WARNING", EventInputInvalid, "session id required")
	}
	rows, err := model.SessionsByUserId(c.Ctx, callerId)
	if err != nil {
		return false, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	owned := false
	for _, row := range rows {
		if row.Id == sessionId {
			owned = true
			break
		}
	}
	if !owned {
		return false, service.Fail(&c, "WARNING", service.EventAuthForbidden, "action not allowed")
	}
	if err := model.SessionDelete(c.Ctx, sessionId); err != nil {
		return false, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if sessionId == service.GetSessionID(ctx) {
		service.ClearRefreshCookie(ctx)
	}
	return true, nil
}

func (r *Resolver) SessionsDelete(ctx context.Context, args struct{ UserId *string }) (bool, error) {
	c := newContext(ctx, "Sessions Delete By User Id")
	callerId := service.GetUserId(ctx)

	service.Logger(&c, "entered")

	targetId := callerId
	if args.UserId != nil && strings.TrimSpace(*args.UserId) != "" {
		targetId = strings.TrimSpace(*args.UserId)
	}

	if err := requireSelfOr(c, callerId, targetId, "session", model.PermAdmin); err != nil {
		return false, err
	}

	service.Logger(&c, "deleting sessions for user id: "+targetId)

	err := model.SessionsDeleteByUserId(c.Ctx, targetId)
	if err != nil {
		return false, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}

	if targetId == callerId {
		service.ClearRefreshCookie(ctx)
	}

	return true, nil
}

func (r *Resolver) EmailVerification(ctx context.Context, args struct{ Token string }) (bool, error) {
	c := newContext(ctx, "Email Verification")
	service.Logger(&c, "entered")

	ok, err := store.EmailVerificationUsable(c.Ctx, strings.TrimSpace(args.Token), store.PurposeRegister)
	if err != nil {
		return false, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !ok {
		service.Event(&c, "WARNING", "auth.token_rejected", "token not usable")
	}
	return ok, nil
}

func (r *Resolver) EmailChangeLink(ctx context.Context, args struct{ Token string }) (bool, error) {
	c := newContext(ctx, "Email Change Link")
	service.Logger(&c, "entered")

	ok, err := store.EmailVerificationUsable(c.Ctx, strings.TrimSpace(args.Token), store.PurposeChange)
	if err != nil {
		return false, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !ok {
		service.Event(&c, "WARNING", "auth.token_rejected", "token not usable")
	}
	return ok, nil
}

func (r *Resolver) EmailVerify(ctx context.Context, args struct {
	Input EmailVerifyInput
}) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Email Verify")
	service.Logger(&c, "entered")

	person, err := personFromToken(c, args.Input.Token, store.PurposeRegister)
	if err != nil {
		return nil, err
	}
	blocked, err := store.VerificationAttemptsBlocked(c.Ctx, person.Id, store.PurposeRegister)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if blocked {
		service.NoteUser(c.Ctx, person.Id)
		return nil, failInvalidToken(c, EventVerificationLocked)
	}
	user, err := model.UserGetByPersonId(c.Ctx, person.Id)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if user == nil {
		return nil, failInvalidToken(c, EventTokenRejected)
	}
	service.NoteUser(c.Ctx, user.UserId)
	match, err := store.ShibbolethCheck(c.Ctx, user.UserId, args.Input.Password)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !match {
		if err := store.RecordVerificationFailure(c.Ctx, person.Id, store.PurposeRegister); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		return nil, failInvalidToken(c, EventPasswordIncorrect)
	}
	person.Validated = true
	if err := model.PersonSave(c.Ctx, person); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := finishVerification(c, person.Id, store.PurposeRegister); err != nil {
		return nil, err
	}
	return openSession(ctx, c, user.UserId)
}

func (r *Resolver) EmailChangeVerify(ctx context.Context, args struct {
	Input EmailChangeVerifyInput
}) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Email Change Verify")
	service.Logger(&c, "entered")

	token := strings.TrimSpace(args.Input.Token)
	person, err := personFromToken(c, token, store.PurposeChange)
	if err != nil {
		return nil, err
	}
	blocked, err := store.VerificationAttemptsBlocked(c.Ctx, person.Id, store.PurposeChange)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if blocked {
		service.NoteUser(c.Ctx, person.Id)
		return nil, failInvalidToken(c, EventVerificationLocked)
	}
	user, err := model.UserGetByPersonId(c.Ctx, person.Id)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if user == nil {
		return nil, failInvalidToken(c, EventTokenRejected)
	}
	service.NoteUser(c.Ctx, user.UserId)
	match, err := store.ShibbolethCheck(c.Ctx, user.UserId, args.Input.Password)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !match {
		if err := store.RecordVerificationFailure(c.Ctx, person.Id, store.PurposeChange); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		return nil, service.Fail(&c, "WARNING", EventPasswordIncorrect, "password incorrect")
	}
	next, err := store.EmailVerificationNext(c.Ctx, token)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if next == "" {
		return nil, failInvalidToken(c, EventTokenRejected)
	}
	ownerId, err := model.PersonEmailCheck(c.Ctx, next)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if ownerId != "" && ownerId != person.Id {
		return nil, failInvalidToken(c, EventEmailTaken)
	}
	old := person.Email
	if err := model.PersonSaveEmail(c.Ctx, person, next); err != nil {
		if errors.Is(err, model.ErrEmailTaken) {
			return nil, failInvalidToken(c, EventEmailTaken)
		}
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	enqueueEmailChanged(ctx, c, old, next)
	if err := finishVerification(c, person.Id, store.PurposeChange); err != nil {
		return nil, err
	}
	if err := finishVerification(c, person.Id, store.PurposeReset); err != nil {
		return nil, err
	}
	if err := model.SessionsDeleteByUserId(c.Ctx, user.UserId); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return openSession(ctx, c, user.UserId)
}

func enqueueEmailChanged(ctx context.Context, c service.ContextDetail, old, next string) {
	params := url.Values{}
	params.Set("old", old)
	params.Set("next", next)
	params.Set("base", service.GetPublicBaseURL(ctx))
	name := task.EmailChangedTaskName(old, time.Now())
	if err := service.Enqueue(ctx, service.QueueEmail, task.EmailChangedPath, name, params); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
		return
	}
	service.Event(&c, "INFO", "account.enqueued", "email changed for "+old)
}

func (r *Resolver) InviteAccept(ctx context.Context, args struct {
	Input InviteAcceptInput
}) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Invite Accept")
	service.Logger(&c, "entered")

	firstName, err := cleanName(c, "first name", args.Input.FirstName)
	if err != nil {
		return nil, err
	}
	lastName, err := cleanName(c, "last name", args.Input.LastName)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(args.Input.Password); err != nil {
		return nil, err
	}

	person, err := personFromToken(c, args.Input.Token, store.PurposeInvite)
	if err != nil {
		return nil, err
	}
	exists, err := model.UserPersonIdCheck(c.Ctx, person.Id)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if exists {
		service.NoteUser(c.Ctx, person.Id)
		if dropErr := dropVerificationTasks(c, person.Id, store.PurposeInvite); dropErr != nil {
			service.Event(&c, "ERROR", "app.error", dropErr.Error())
		}
		if delErr := store.EmailVerificationDelete(c.Ctx, person.Id, store.PurposeInvite); delErr != nil {
			service.Event(&c, "ERROR", "app.error", delErr.Error())
		}
		return nil, failInvalidToken(c, EventInviteUsed)
	}
	person.FirstName = firstName
	person.LastName = lastName
	person.Validated = true
	if err := model.PersonSave(c.Ctx, person); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	userId, err := provisionUser(c, person.Id, args.Input.Password)
	if err != nil {
		return nil, err
	}
	if err := finishVerification(c, person.Id, store.PurposeInvite); err != nil {
		return nil, err
	}
	return openSession(ctx, c, userId)
}

func (r *Resolver) PasswordReset(ctx context.Context, args struct {
	Input PasswordResetInput
}) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Password Reset")
	service.Logger(&c, "entered")

	if err := validatePassword(args.Input.Password); err != nil {
		return nil, err
	}
	person, err := personFromToken(c, args.Input.Token, store.PurposeReset)
	if err != nil {
		return nil, err
	}
	user, err := model.UserGetByPersonId(c.Ctx, person.Id)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if user == nil {
		return nil, failInvalidToken(c, EventTokenRejected)
	}
	service.NoteUser(c.Ctx, user.UserId)
	if !person.Validated {
		return nil, failInvalidToken(c, EventUnverified)
	}

	if _, err := store.ShibbolethSave(c.Ctx, user.UserId, args.Input.Password); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := model.SessionsDeleteByUserId(c.Ctx, user.UserId); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := finishVerification(c, person.Id, store.PurposeReset); err != nil {
		return nil, err
	}
	return openSession(ctx, c, user.UserId)
}

func (r *Resolver) PasswordChange(ctx context.Context, args struct {
	Input PasswordChangeInput
}) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Password Change")
	service.Logger(&c, "entered")

	if err := validatePassword(args.Input.Password); err != nil {
		return nil, err
	}
	userId := service.GetUserId(ctx)
	if err := requireUser(c, userId); err != nil {
		return nil, err
	}
	service.NoteUser(c.Ctx, userId)
	personId, err := model.UserGetPersonIdFromUserId(c.Ctx, userId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if personId == "" {
		return nil, service.Fail(&c, "WARNING", EventPersonMissing, "person not found")
	}
	person, err := model.PersonGet(c.Ctx, personId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	limited, err := loginLimited(ctx, c, person.Email)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if limited {
		return nil, service.Fail(&c, "WARNING", EventLoginLimited, "password incorrect")
	}
	match, err := store.ShibbolethCheck(c.Ctx, userId, args.Input.Current)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !match {
		if err := recordLoginFailure(ctx, c, person.Email); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		return nil, service.Fail(&c, "WARNING", EventPasswordIncorrect, "password incorrect")
	}
	if args.Input.Current == args.Input.Password {
		return nil, service.Fail(&c, "WARNING", EventInputInvalid, "choose a different password")
	}
	if _, err := store.ShibbolethSave(c.Ctx, userId, args.Input.Password); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if args.Input.SignOut {
		if err := model.SessionsDeleteByUserId(c.Ctx, userId); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
	}
	if err := finishVerification(c, person.Id, store.PurposeReset); err != nil {
		return nil, err
	}
	if err := model.RateClear(c.Ctx, store.LoginEmailAction, loginSubject(person.Email)); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
	}
	if !args.Input.SignOut {
		return nil, nil
	}
	return openSession(ctx, c, userId)
}

func finishVerification(c service.ContextDetail, personId, purpose string) error {
	if err := dropVerificationTasks(c, personId, purpose); err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := store.EmailVerificationDelete(c.Ctx, personId, purpose); err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := store.ClearVerificationAttempts(c.Ctx, personId, purpose); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
	}
	return nil
}

func dropVerificationTasks(c service.ContextDetail, personId, purpose string) error {
	rows, _, err := store.PurposeVerifications(c.Ctx, personId, purpose)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.TaskName == "" {
			continue
		}
		if err := service.DeleteTask(c.Ctx, service.QueueEmail, row.TaskName); err != nil {
			service.Event(&c, "ERROR", "app.error", err.Error())
		}
	}
	return nil
}

func personFromToken(c service.ContextDetail, token, purpose string) (*model.Person, error) {
	personId, err := store.EmailVerificationOpen(c.Ctx, strings.TrimSpace(token), purpose)
	if err != nil {
		if errors.Is(err, store.ErrInvalidToken) {
			return nil, failInvalidToken(c, EventTokenRejected)
		}
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	person, err := model.PersonGet(c.Ctx, personId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return person, nil
}
