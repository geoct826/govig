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

	"google.golang.org/appengine/v2/datastore"
)

type PersonRegisterInput struct {
	Email     string
	FirstName string
	LastName  string
	Password  string
}

type RegisterRestartInput struct {
	Token string
}

type PersonInviteInput struct {
	Email string
}

type EmailInput struct {
	Email string
}

type EmailChangeInput struct {
	Email    string
	Password string
	UserId   *string
}

type PasswordForgetInput struct {
	Email  *string
	UserId *string
}

type PersonUpdateInput struct {
	FirstName string
	LastName  string
	UserId    *string
}

func (r *Resolver) PersonRegister(ctx context.Context, args struct {
	Input PersonRegisterInput
}) (*acceptedResolver, error) {
	c := newContext(ctx, "Person Register")
	service.Logger(&c, "entered")

	email, err := model.NormalizeEmail(args.Input.Email)
	if err != nil {
		return nil, err
	}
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
	hash, err := passwordHash(args.Input.Password)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !allowAccountMail(ctx, c, email, "") {
		return accepted(), nil
	}

	person, err := personByEmail(c, email)
	if err != nil {
		return nil, err
	}
	if person != nil {
		user, err := model.UserGetByPersonId(c.Ctx, person.Id)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		if user != nil {
			if !person.Validated {
				exists, err := store.ShibbolethExists(c.Ctx, user.UserId)
				if err != nil {
					return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
				}
				if !exists {
					if err := store.ShibbolethSaveHash(c.Ctx, user.UserId, hash); err != nil {
						return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
					}
				}
			}
			return enqueueRegisterMail(ctx, c, email)
		}
		invited, err := store.EmailVerificationHas(c.Ctx, person.Id, store.PurposeInvite)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		if invited {
			return enqueueRegisterMail(ctx, c, email)
		}
	}

	if person == nil {
		person, err = newPerson(email)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
	}
	person.FirstName = firstName
	person.LastName = lastName
	person.Validated = false
	if err := model.PersonSave(c.Ctx, person); err != nil {
		if errors.Is(err, model.ErrEmailTaken) {
			return enqueueRegisterMail(ctx, c, email)
		}
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if _, err := provisionHashedUser(c, person.Id, hash); err != nil {
		return nil, err
	}
	if err := store.EmailVerificationDelete(c.Ctx, person.Id, store.PurposeInvite); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
	}
	return enqueueRegisterMail(ctx, c, email)
}

func newPerson(email string) (*model.Person, error) {
	id, err := model.RandomID()
	if err != nil {
		return nil, err
	}
	return &model.Person{
		Id:          id,
		Email:       email,
		CreatedTime: time.Now().Format(time.RFC3339),
	}, nil
}

func enqueueMail(ctx context.Context, c service.ContextDetail, path, name, email, infoEvent string) (*acceptedResolver, error) {
	params := url.Values{}
	params.Set("email", email)
	params.Set("base", service.GetPublicBaseURL(ctx))
	if err := service.Enqueue(ctx, service.QueueEmail, path, name, params); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
		return accepted(), nil
	}
	service.Event(&c, "INFO", "account.enqueued", infoEvent)
	return accepted(), nil
}

func enqueueRegisterMail(ctx context.Context, c service.ContextDetail, email string) (*acceptedResolver, error) {
	name := task.RegisterTaskName(email, time.Now())
	return enqueueMail(ctx, c, task.RegisterEmailPath, name, email, "register for "+email)
}

func enqueueResendMail(ctx context.Context, c service.ContextDetail, email string) (*acceptedResolver, error) {
	name := task.ResendTaskName(email, time.Now())
	return enqueueMail(ctx, c, task.ResendEmailPath, name, email, "resend for "+email)
}

func enqueueInviteMail(ctx context.Context, c service.ContextDetail, email string) (*acceptedResolver, error) {
	name := task.InviteTaskName(email, time.Now())
	return enqueueMail(ctx, c, task.InviteEmailPath, name, email, "invite for "+email)
}

func enqueueEmailChange(ctx context.Context, c service.ContextDetail, current, next string) (*acceptedResolver, error) {
	params := url.Values{}
	params.Set("email", current)
	params.Set("next", next)
	params.Set("base", service.GetPublicBaseURL(ctx))
	name := task.EmailChangeTaskName(current, time.Now())
	if err := service.Enqueue(ctx, service.QueueEmail, task.EmailChangePath, name, params); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
		return accepted(), nil
	}
	service.Event(&c, "INFO", "account.enqueued", "email change for "+current)
	return accepted(), nil
}

func (r *Resolver) PersonRegisterRestart(ctx context.Context, args struct {
	Input RegisterRestartInput
}) (*acceptedResolver, error) {
	c := newContext(ctx, "Person Register Restart")
	service.Logger(&c, "entered")

	personId, err := store.EmailVerificationOpen(c.Ctx, strings.TrimSpace(args.Input.Token), store.PurposeRegister)
	if err != nil {
		if errors.Is(err, store.ErrInvalidToken) {
			return nil, failInvalidToken(c, EventTokenRejected)
		}
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	person, err := model.PersonGet(c.Ctx, personId)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		if err := finishVerification(c, personId, store.PurposeRegister); err != nil {
			return nil, err
		}
		return accepted(), nil
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if person.Validated {
		return nil, failInvalidToken(c, EventTokenRejected)
	}

	user, err := model.UserGetByPersonId(c.Ctx, person.Id)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if user != nil {
		if err := model.SessionsDeleteByUserId(c.Ctx, user.UserId); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		if err := store.ShibbolethDelete(c.Ctx, user.UserId); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		if err := model.UserDelete(c.Ctx, person.Id); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
	}
	if err := model.PersonDelete(c.Ctx, person.Id); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := finishVerification(c, person.Id, store.PurposeRegister); err != nil {
		return nil, err
	}
	service.Event(&c, "INFO", "account.restarted", "unverified registration deleted")
	return accepted(), nil
}

func (r *Resolver) PersonInvite(ctx context.Context, args struct {
	Input PersonInviteInput
}) (*acceptedResolver, error) {
	c := newContext(ctx, "Person Invite")
	service.Logger(&c, "entered")

	callerId := service.GetUserId(ctx)
	if err := require(c, callerId, "person", model.PermWrite); err != nil {
		return nil, err
	}

	email, err := model.NormalizeEmail(args.Input.Email)
	if err != nil {
		return nil, err
	}
	if !allowAccountMail(ctx, c, email, callerId) {
		return accepted(), nil
	}
	person, err := personByEmail(c, email)
	if err != nil {
		return nil, err
	}
	if person != nil {
		exists, err := model.UserPersonIdCheck(c.Ctx, person.Id)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		if exists {
			service.Event(&c, "WARNING", "auth.invite_exists", "invite skipped for "+email)
			return accepted(), nil
		}
	} else {
		person, err = newPerson(email)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		if err := model.PersonSave(c.Ctx, person); err != nil {
			if errors.Is(err, model.ErrEmailTaken) {
				service.Event(&c, "WARNING", "auth.invite_exists", "invite skipped for "+email)
				return accepted(), nil
			}
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
	}

	return enqueueInviteMail(ctx, c, email)
}

func (r *Resolver) EmailVerificationResend(ctx context.Context, args struct {
	Input EmailInput
}) (*acceptedResolver, error) {
	c := newContext(ctx, "Email Verification Resend")
	service.Logger(&c, "entered")

	email, err := model.NormalizeEmail(args.Input.Email)
	if err != nil {
		return nil, err
	}
	if !allowAccountMail(ctx, c, email, "") {
		return accepted(), nil
	}
	return enqueueResendMail(ctx, c, email)
}

func (r *Resolver) EmailChange(ctx context.Context, args struct {
	Input EmailChangeInput
}) (*acceptedResolver, error) {
	c := newContext(ctx, "Email Change")
	service.Logger(&c, "entered")

	callerId := service.GetUserId(ctx)
	targetId := optionalUserId(callerId, args.Input.UserId)
	if err := requireSelfOr(c, callerId, targetId, "person", model.PermAdmin); err != nil {
		return nil, err
	}
	service.NoteUser(c.Ctx, callerId)
	callerPersonId, err := model.UserGetPersonIdFromUserId(c.Ctx, callerId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if callerPersonId == "" {
		return nil, service.Fail(&c, "WARNING", EventPersonMissing, "person not found")
	}
	callerPerson, err := model.PersonGet(c.Ctx, callerPersonId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	limited, err := loginLimited(ctx, c, callerPerson.Email)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if limited {
		return nil, service.Fail(&c, "WARNING", EventLoginLimited, "password incorrect")
	}
	match, err := store.ShibbolethCheck(c.Ctx, callerId, args.Input.Password)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !match {
		if err := recordLoginFailure(ctx, c, callerPerson.Email); err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		return nil, service.Fail(&c, "WARNING", EventPasswordIncorrect, "password incorrect")
	}
	next, err := model.NormalizeEmail(args.Input.Email)
	if err != nil {
		return nil, err
	}
	personId, err := model.UserGetPersonIdFromUserId(c.Ctx, targetId)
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
	if next == person.Email {
		return nil, service.Fail(&c, "WARNING", EventInputInvalid, "that is already your email")
	}
	if !allowAccountMail(ctx, c, next, "") {
		return accepted(), nil
	}
	return enqueueEmailChange(ctx, c, person.Email, next)
}

func (r *Resolver) PasswordForget(ctx context.Context, args struct {
	Input PasswordForgetInput
}) (*acceptedResolver, error) {
	c := newContext(ctx, "Password Forget")
	service.Logger(&c, "entered")

	var email string
	if targetId := optionalUserId("", args.Input.UserId); targetId != "" {
		callerId := service.GetUserId(ctx)
		if err := requireSelfOr(c, callerId, targetId, "person", model.PermAdmin); err != nil {
			return nil, err
		}
		personId, err := model.UserGetPersonIdFromUserId(c.Ctx, targetId)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		if personId == "" {
			service.Event(&c, "WARNING", EventPersonMissing, "person not found")
			return accepted(), nil
		}
		person, err := model.PersonGet(c.Ctx, personId)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		email = person.Email
	} else if args.Input.Email != nil {
		var err error
		email, err = model.NormalizeEmail(*args.Input.Email)
		if err != nil {
			service.Event(&c, "WARNING", "auth.email_invalid", "email invalid")
			return accepted(), nil
		}
	} else {
		service.Event(&c, "WARNING", EventInputInvalid, "email not found")
		return accepted(), nil
	}
	if !allowAccountMail(ctx, c, email, "") {
		return accepted(), nil
	}
	name := task.ForgetPasswordTaskName(email, time.Now())
	return enqueueMail(ctx, c, task.ForgetPasswordEmailPath, name, email, "forget password for "+email)
}

func (r *Resolver) PersonUpdate(ctx context.Context, args struct {
	Input PersonUpdateInput
}) (*personDetailResolver, error) {
	c := newContext(ctx, "Person Update")
	callerId := service.GetUserId(ctx)
	targetId := optionalUserId(callerId, args.Input.UserId)

	service.Logger(&c, "entered")

	if err := requireSelfOr(c, callerId, targetId, "person", model.PermAdmin); err != nil {
		return nil, err
	}

	service.Logger(&c, "updating user id: "+targetId)

	personId, err := model.UserGetPersonIdFromUserId(c.Ctx, targetId)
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

	if person.FirstName != args.Input.FirstName {
		person.FirstName = args.Input.FirstName
	}

	if person.LastName != args.Input.LastName {
		person.LastName = args.Input.LastName
	}

	err = model.PersonSave(c.Ctx, person)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}

	return newPersonDetail(c, callerId, targetId, personId, person), nil
}

func personByEmail(c service.ContextDetail, email string) (*model.Person, error) {
	personId, err := model.PersonEmailCheck(c.Ctx, email)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if personId == "" {
		return nil, nil
	}
	person, err := model.PersonGet(c.Ctx, personId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return person, nil
}
