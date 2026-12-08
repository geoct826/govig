package account

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	passwordvalidator "github.com/wagslane/go-password-validator"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

// Feature event strings for Fail; same names as docs/logging.md.
const (
	EventPasswordIncorrect  = "auth.password_incorrect"
	EventEmailNotFound      = "auth.email_not_found"
	EventLoginLimited       = "auth.login_limited"
	EventOTPLimited         = "auth.otp_limited"
	EventTokenRejected      = "auth.token_rejected"
	EventVerificationLocked = "auth.verification_locked"
	EventUnverified         = "auth.unverified"
	EventInviteUsed         = "auth.invite_used"
	EventEmailTaken         = "auth.email_taken"
	EventPersonMissing      = "account.person_missing"
	EventInputInvalid       = "account.input_invalid"
)

const (
	msgLoginOpaque = "email/password not found"
	msgOTPLimited  = "Too many code request. Please try again in a minute"
)

type acceptedResolver struct{}

func (r *acceptedResolver) Accepted() bool {
	return true
}

func accepted() *acceptedResolver {
	return &acceptedResolver{}
}

func cleanName(c service.ContextDetail, label, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return "", service.Fail(&c, "WARNING", EventInputInvalid, label+" is invalid")
	}
	return name, nil
}

func failInvalidToken(c service.ContextDetail, code string) error {
	return service.FailOpaque(&c, "WARNING", code, "invalid token")
}

func validatePassword(password string) error {
	if len(password) > store.PasswordMaxBytes {
		return fmt.Errorf("password must be at most %d bytes", store.PasswordMaxBytes)
	}
	return passwordvalidator.Validate(password, store.PasswordMinEntropy)
}

func loginSubject(email string) string {
	if email == "" {
		return "-"
	}
	return email
}

func loginLimited(ctx context.Context, c service.ContextDetail, email string) (bool, error) {
	email = loginSubject(email)
	emailBlocked, err := model.RateBlocked(c.Ctx, store.LoginEmailAction, email, store.LoginEmailLimit, store.LoginEmailWindow)
	if err != nil {
		return false, err
	}
	ipBlocked, err := model.RateBlocked(c.Ctx, store.LoginIPAction, service.GetUserIP(ctx), store.LoginIPLimit, store.LoginIPWindow)
	if err != nil {
		return false, err
	}
	return emailBlocked || ipBlocked, nil
}

func recordLoginFailure(ctx context.Context, c service.ContextDetail, email string) error {
	email = loginSubject(email)
	if _, err := model.RateHit(c.Ctx, store.LoginEmailAction, email, store.LoginEmailLimit, store.LoginEmailWindow); err != nil {
		return err
	}
	_, err := model.RateHit(c.Ctx, store.LoginIPAction, service.GetUserIP(ctx), store.LoginIPLimit, store.LoginIPWindow)
	return err
}

func allowOTPMail(c service.ContextDetail, email string) error {
	allowed, err := model.RateHit(c.Ctx, store.OTPEmailAction, email, store.OTPEmailLimit, store.OTPEmailWindow)
	if err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !allowed {
		return service.Fail(&c, "WARNING", EventOTPLimited, msgOTPLimited)
	}
	return nil
}

func allowOTPDevice(c service.ContextDetail, deviceId string) error {
	allowed, err := model.RateHit(
		c.Ctx,
		store.OTPDeviceAction,
		deviceId,
		store.OTPDeviceLimit,
		store.OTPDeviceWindow,
	)
	if err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !allowed {
		return service.Fail(&c, "WARNING", EventOTPLimited, msgOTPLimited)
	}
	return nil
}

func allowAccountMail(ctx context.Context, c service.ContextDetail, email, userId string) bool {
	checks := []struct {
		action  string
		subject string
		limit   int
		window  time.Duration
	}{
		{store.MailEmailAction, email, store.MailEmailLimit, store.MailEmailWindow},
		{store.MailIPAction, service.GetUserIP(ctx), store.MailIPLimit, store.MailIPWindow},
	}
	if userId != "" {
		checks = append(checks, struct {
			action  string
			subject string
			limit   int
			window  time.Duration
		}{store.InviteUserAction, userId, store.InviteUserLimit, store.InviteUserWindow})
	}
	for _, check := range checks {
		allowed, err := model.RateHit(c.Ctx, check.action, check.subject, check.limit, check.window)
		if err != nil {
			service.Event(&c, "ERROR", "app.error", err.Error())
			return false
		}
		if !allowed {
			service.Event(&c, "WARNING", "auth.rate_limited", "rate limit "+check.action)
			return false
		}
	}
	return true
}

func registerStillPending(c service.ContextDetail, person *model.Person) (bool, error) {
	if person.Validated {
		return false, nil
	}
	return store.EmailVerificationHas(c.Ctx, person.Id, store.PurposeRegister)
}

func deliverText(c service.ContextDetail, email string, mail store.AccountMail) {
	service.Logger(&c, "sending "+mail.Subject+" to "+email)
	if err := helper.SendRendered(email, mail.Subject, mail.Intro, mail.Path); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
	}
}

func passwordHash(password string) (string, error) {
	return helper.CryptHash(password, store.PasswordBcryptCost)
}

func provisionUser(c service.ContextDetail, personId, password string) (string, error) {
	hash, err := passwordHash(password)
	if err != nil {
		return "", service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return provisionHashedUser(c, personId, hash)
}

func provisionHashedUser(c service.ContextDetail, personId, hash string) (string, error) {
	userId, err := model.UserSave(c.Ctx, personId)
	if err != nil {
		return "", service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if err := store.ShibbolethSaveHash(c.Ctx, userId, hash); err != nil {
		return "", service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return userId, nil
}

// requireUser refuses an empty caller. Use for self-only mutations (no scope).
func requireUser(c service.ContextDetail, userId string) error {
	if userId == "" {
		return service.Fail(&c, "WARNING", service.EventAuthInvalid, "invalid token")
	}
	return nil
}

// require refuses an empty caller or a scope below need. Levels are model.Perm*.
func require(c service.ContextDetail, userId, scope string, need int32) error {
	if err := requireUser(c, userId); err != nil {
		return err
	}
	have, err := model.ScopeGetFromUserId(c.Ctx, scope, userId)
	if err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !model.PermCovers(have, need) {
		return service.Fail(&c, "WARNING", service.EventAuthForbidden, "action not allowed")
	}
	return nil
}

// optionalUserId returns the trimmed userId when set, otherwise callerId.
func optionalUserId(callerId string, userId *string) string {
	if userId != nil {
		if id := strings.TrimSpace(*userId); id != "" {
			return id
		}
	}
	return callerId
}

// requireSelfOr allows the caller to act on their own id with no scope check.
// Another target requires scope at need (same as require).
func requireSelfOr(c service.ContextDetail, callerId, targetId, scope string, need int32) error {
	if err := requireUser(c, callerId); err != nil {
		return err
	}
	if callerId == targetId {
		return nil
	}
	return require(c, callerId, scope, need)
}

// scopeAllows is for field resolvers that hide a value instead of returning an error.
func scopeAllows(c service.ContextDetail, userId, scope string, need int32) bool {
	have, err := model.ScopeGetFromUserId(c.Ctx, scope, userId)
	if err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
		return false
	}
	return model.PermCovers(have, need)
}

// allowsSelfOr is true for the caller's own id, or when scopeAllows is true for another id.
func allowsSelfOr(c service.ContextDetail, callerId, targetId, scope string, need int32) bool {
	if callerId != "" && callerId == targetId {
		return true
	}
	return scopeAllows(c, callerId, scope, need)
}

func openSession(ctx context.Context, c service.ContextDetail, userId string) (*sessionDetailResolver, error) {
	service.NoteUser(c.Ctx, userId)
	deviceId := service.GetDeviceID(ctx)
	userAgent := service.GetUserAgent(ctx)
	if model.ValidDeviceID(deviceId) {
		if err := model.DeviceTouch(c.Ctx, deviceId, userId, userAgent); err != nil {
			service.Event(&c, "ERROR", "app.error", err.Error())
			deviceId = ""
		}
	} else {
		deviceId = ""
	}
	sessionToken, sessionId, expiresAt, err := model.SessionSave(c.Ctx, userId, deviceId, userAgent)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.NoteSession(c.Ctx, sessionId)
	service.Logger(&c, "session opened")
	accessToken, err := service.AccessJWT(c.Ctx, userId, sessionId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	refreshToken, err := service.RefreshJWT(userId, sessionId, sessionToken, expiresAt)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.SetRefreshCookie(ctx, refreshToken, expiresAt)
	return &sessionDetailResolver{c: c, userId: userId, accessToken: accessToken, refreshToken: refreshToken}, nil
}

func provisionPasswordlessUser(c service.ContextDetail, personId string) (string, error) {
	userId, err := model.UserSave(c.Ctx, personId)
	if err != nil {
		return "", service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return userId, nil
}

var errCookieRejected = errors.New("refresh cookie rejected")

func readCookieSession(ctx context.Context, c service.ContextDetail) (string, string, time.Time, error) {
	reject := func(level, event, message string) (string, string, time.Time, error) {
		service.Event(&c, level, event, message)
		service.ClearRefreshCookie(ctx)
		return "", "", time.Time{}, errCookieRejected
	}

	refreshToken := service.GetRefreshToken(ctx)
	sessionId := service.GetSessionID(ctx)
	if refreshToken == "" || sessionId == "" {
		return reject("WARNING", "auth.refresh_missing", "refresh cookie missing")
	}

	raw, err := base64.StdEncoding.DecodeString(sessionId)
	if err != nil {
		return reject("WARNING", "auth.session_invalid", "invalid session key")
	}
	parts := strings.Split(string(raw), "/")
	if len(parts) < 2 || parts[0] == "" {
		return reject("WARNING", "auth.session_invalid", "invalid session key")
	}
	generated, err := time.Parse(time.RFC3339, parts[1])
	if err != nil {
		return reject("ERROR", "app.error", err.Error())
	}
	userId := parts[0]

	state, err := model.SessionCheck(c.Ctx, sessionId, refreshToken)
	switch state {
	case model.SessionCurrent:
		service.NoteUser(c.Ctx, userId)
		service.NoteSession(c.Ctx, sessionId)
		return userId, sessionId, generated, nil
	case model.SessionStale:
		service.NoteUser(c.Ctx, userId)
		return reject("WARNING", "auth.refresh_stale", "stale refresh cookie")
	case model.SessionUnavailable:
		if err != nil {
			service.Event(&c, "ERROR", "app.error", err.Error())
		}
		return "", "", time.Time{}, model.ErrSessionUnavailable
	default:
		service.NoteUser(c.Ctx, userId)
		service.Event(&c, "WARNING", "auth.refresh_invalid", "refresh session rejected")
		if err != nil {
			service.Event(&c, "ERROR", "app.error", err.Error())
		}
		if delErr := model.SessionDelete(c.Ctx, sessionId); delErr != nil {
			service.Event(&c, "ERROR", "app.error", delErr.Error())
		}
		service.ClearRefreshCookie(ctx)
		return "", "", time.Time{}, errCookieRejected
	}
}
