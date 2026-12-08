package account

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/feature/account/task"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const msgCodeOpaque = "invalid code"

type SessionCodeVerifyInput struct {
	Email string
	Code  string
}

type PersonCodeCompleteInput struct {
	SignupToken string
	FirstName   string
	LastName    string
}

type sessionCodeDetailResolver struct {
	needsName   bool
	signupToken string
	session     *sessionDetailResolver
}

func (r *sessionCodeDetailResolver) NeedsName() bool { return r.needsName }

func (r *sessionCodeDetailResolver) SignupToken() string { return r.signupToken }

func (r *sessionCodeDetailResolver) Session() *sessionDetailResolver { return r.session }

func (r *Resolver) SessionCodeRequest(ctx context.Context, args struct {
	Input EmailInput
}) (*acceptedResolver, error) {
	c := newContext(ctx, "Session Code Request")
	service.Logger(&c, "entered")

	email, err := model.NormalizeEmail(args.Input.Email)
	if err != nil {
		return nil, err
	}
	deviceId, err := requireDeviceID(ctx, c)
	if err != nil {
		return nil, err
	}
	if err := allowOTPMail(c, email); err != nil {
		return nil, err
	}
	if err := allowOTPDevice(c, deviceId); err != nil {
		return nil, err
	}
	if !allowAccountMail(ctx, c, email, "") {
		return accepted(), nil
	}

	person, err := personByEmail(c, email)
	if err != nil {
		return nil, err
	}
	if person == nil {
		person, err = newPerson(email)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		person.Validated = false
		if err := model.PersonSave(c.Ctx, person); err != nil {
			if errors.Is(err, model.ErrEmailTaken) {
				return enqueueOTPMail(ctx, c, email)
			}
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
	}
	return enqueueOTPMail(ctx, c, email)
}

func enqueueOTPMail(ctx context.Context, c service.ContextDetail, email string) (*acceptedResolver, error) {
	name := task.OTPTaskName(email, time.Now())
	return enqueueMail(ctx, c, task.OTPEmailPath, name, email, "otp for "+email)
}

func (r *Resolver) SessionCodeVerify(ctx context.Context, args struct {
	Input SessionCodeVerifyInput
}) (*sessionCodeDetailResolver, error) {
	c := newContext(ctx, "Session Code Verify")
	service.Logger(&c, "entered")

	email, err := model.NormalizeEmail(args.Input.Email)
	if err != nil {
		return nil, err
	}
	person, err := personByEmail(c, email)
	if err != nil {
		return nil, err
	}
	if err := verifyOTP(c, person, args.Input.Code); err != nil {
		return nil, err
	}
	if err := model.RateClear(c.Ctx, store.OTPEmailAction, email); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
	}

	if person.Validated && strings.TrimSpace(person.FirstName) != "" && strings.TrimSpace(person.LastName) != "" {
		user, err := model.UserGetByPersonId(c.Ctx, person.Id)
		if err != nil {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
		userId := ""
		if user != nil {
			userId = user.UserId
		} else {
			userId, err = provisionPasswordlessUser(c, person.Id)
			if err != nil {
				return nil, err
			}
		}
		session, err := openSession(ctx, c, userId)
		if err != nil {
			return nil, err
		}
		return &sessionCodeDetailResolver{session: session}, nil
	}

	token, err := store.MintSignupToken(c.Ctx, person.Id)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return &sessionCodeDetailResolver{needsName: true, signupToken: token}, nil
}

func (r *Resolver) PersonCodeComplete(ctx context.Context, args struct {
	Input PersonCodeCompleteInput
}) (*sessionDetailResolver, error) {
	c := newContext(ctx, "Person Code Complete")
	service.Logger(&c, "entered")

	firstName, err := cleanName(c, "first name", args.Input.FirstName)
	if err != nil {
		return nil, err
	}
	lastName, err := cleanName(c, "last name", args.Input.LastName)
	if err != nil {
		return nil, err
	}

	person, err := personFromToken(c, args.Input.SignupToken, store.PurposeSignup)
	if err != nil {
		return nil, err
	}
	service.NoteUser(c.Ctx, person.Id)

	person.FirstName = firstName
	person.LastName = lastName
	person.Validated = true
	if err := model.PersonSave(c.Ctx, person); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}

	user, err := model.UserGetByPersonId(c.Ctx, person.Id)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	userId := ""
	if user != nil {
		userId = user.UserId
	} else {
		userId, err = provisionPasswordlessUser(c, person.Id)
		if err != nil {
			return nil, err
		}
	}
	if err := finishVerification(c, person.Id, store.PurposeSignup); err != nil {
		return nil, err
	}
	return openSession(ctx, c, userId)
}

func verifyOTP(c service.ContextDetail, person *model.Person, code string) error {
	if person == nil {
		return service.FailOpaque(&c, "WARNING", EventTokenRejected, msgCodeOpaque)
	}
	service.NoteUser(c.Ctx, person.Id)

	blocked, err := store.VerificationAttemptsBlocked(c.Ctx, person.Id, store.PurposeOTP)
	if err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if blocked {
		return service.FailOpaque(&c, "WARNING", EventVerificationLocked, msgCodeOpaque)
	}

	taskName, err := store.ConsumeOTP(c.Ctx, person.Id, code)
	if err != nil {
		if errors.Is(err, store.ErrInvalidToken) {
			return service.FailOpaque(&c, "WARNING", EventTokenRejected, msgCodeOpaque)
		}
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := service.DeleteTask(c.Ctx, service.QueueEmail, taskName); err != nil {
		service.Event(&c, "ERROR", service.EventAppError, err.Error())
	}
	return finishVerification(c, person.Id, store.PurposeOTP)
}
