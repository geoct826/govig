package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/geoct826/govig/model"

	"google.golang.org/appengine/v2/datastore"
)

func SignupTokenStatusRateAllowed(ctx context.Context, ip string) (bool, error) {
	return model.RateHit(ctx, SignupTokenStatusIPAction, ip, SignupTokenStatusIPLimit, SignupTokenStatusIPWindow)
}

const (
	PurposeRegister         = "register"
	PurposeInvite           = "invite"
	PurposeReset            = "reset"
	PurposeChange           = "change"
	PurposeOTP              = "otp"
	PurposeSignup           = "signup"
	registerTTL             = 24 * time.Hour
	changeTTL               = 24 * time.Hour
	inviteTTL               = 7 * 24 * time.Hour
	resetTTL                = 30 * time.Minute
	otpTTL                  = 15 * time.Minute
	signupTTL               = 30 * time.Minute
	maxVerificationAttempts = 5
	otpModulus              = 1000000
	emailVerificationKind   = "EmailVerification"
)

var ErrInvalidToken = errors.New("invalid token")

type EmailVerification struct {
	TokenHash    string    `datastore:"TokenHash"`
	PersonId     string    `datastore:"PersonId"`
	Purpose      string    `datastore:"Purpose"`
	ExpiresAt    time.Time `datastore:"ExpiresAt"`
	Attempts     int       `datastore:"Attempts"`
	PendingToken string    `datastore:"PendingToken,noindex"`
	TaskName     string    `datastore:"TaskName,noindex"`
	NextEmail    string    `datastore:"NextEmail,noindex"`
}

func putVerification(ctx context.Context, personId, purpose, taskName, nextEmail string, keepRaw bool) (string, *datastore.Key, error) {
	ttl, err := ttlFor(purpose)
	if err != nil {
		return "", nil, err
	}
	id, err := model.RandomID()
	if err != nil {
		return "", nil, err
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(secret)
	token := id + "." + base64.RawURLEncoding.EncodeToString(secret)
	row := &EmailVerification{
		TokenHash: hex.EncodeToString(sum[:]),
		PersonId:  personId,
		Purpose:   purpose,
		ExpiresAt: time.Now().Add(ttl),
		TaskName:  taskName,
		NextEmail: nextEmail,
	}
	if keepRaw {
		row.PendingToken = token
	}
	key := datastore.NewKey(ctx, emailVerificationKind, id, 0, nil)
	if _, err := datastore.Put(ctx, key, row); err != nil {
		return "", nil, err
	}
	return token, key, nil
}

func LivePendingToken(rows []*EmailVerification, purpose, taskName string, now time.Time) string {
	for _, row := range rows {
		if row.Purpose == purpose && row.ExpiresAt.After(now) && row.PendingToken != "" && row.TaskName == taskName {
			return row.PendingToken
		}
	}
	return ""
}

func PurposeVerifications(ctx context.Context, personId, purpose string) ([]*EmailVerification, []*datastore.Key, error) {
	rows, keys, err := emailVerifications(ctx, personId)
	if err != nil || len(rows) == 0 {
		return nil, nil, err
	}
	var out []*EmailVerification
	var outKeys []*datastore.Key
	for i, row := range rows {
		if row.Purpose == purpose {
			out = append(out, row)
			outKeys = append(outKeys, keys[i])
		}
	}
	return out, outKeys, nil
}

func MintPending(ctx context.Context, personId, purpose, taskName, nextEmail string) (string, *datastore.Key, error) {
	rows, keys, err := PurposeVerifications(ctx, personId, purpose)
	if err != nil {
		return "", nil, err
	}
	now := time.Now()
	var expired []*datastore.Key
	for i, row := range rows {
		if !row.ExpiresAt.After(now) {
			expired = append(expired, keys[i])
		}
	}
	if len(expired) > 0 {
		if err := datastore.DeleteMulti(ctx, expired); err != nil {
			return "", nil, err
		}
	}
	return putVerification(ctx, personId, purpose, taskName, nextEmail, true)
}

func ReleaseOthers(ctx context.Context, personId, purpose string, keep *datastore.Key) ([]string, error) {
	rows, keys, err := PurposeVerifications(ctx, personId, purpose)
	if err != nil {
		return nil, err
	}
	var names []string
	var drop []*datastore.Key
	var errs []error
	for i, row := range rows {
		if keep != nil && keys[i].Equal(keep) {
			row.PendingToken = ""
			if _, err := datastore.Put(ctx, keys[i], row); err != nil {
				errs = append(errs, err)
			}
			continue
		}
		if row.TaskName != "" {
			names = append(names, row.TaskName)
		}
		drop = append(drop, keys[i])
	}
	if len(drop) > 0 {
		if err := datastore.DeleteMulti(ctx, drop); err != nil {
			errs = append(errs, err)
		}
	}
	return names, errors.Join(errs...)
}

// SignupStatus is a read-only signup-token check; it does not consume the token or increment Attempts.
type SignupStatus struct {
	Valid     bool
	Reason    string
	ExpiresAt time.Time
}

func EmailVerificationSignupStatus(ctx context.Context, token string, now time.Time) SignupStatus {
	id, secret, err := parseToken(token)
	if err != nil {
		return SignupStatus{Reason: "invalid"}
	}
	key := datastore.NewKey(ctx, emailVerificationKind, id, 0, nil)
	var row EmailVerification
	if err := datastore.Get(ctx, key, &row); err != nil {
		return SignupStatus{Reason: "invalid"}
	}
	if row.Purpose != PurposeSignup {
		return SignupStatus{Reason: "invalid"}
	}
	if !tokenHashMatches(secret, row.TokenHash) {
		return SignupStatus{Reason: "invalid"}
	}
	exp := row.ExpiresAt.UTC()
	if row.Attempts >= maxVerificationAttempts || !row.ExpiresAt.After(now) {
		return SignupStatus{Reason: "expired", ExpiresAt: exp}
	}
	return SignupStatus{Valid: true, ExpiresAt: exp}
}

func EmailVerificationUsable(ctx context.Context, token, purpose string) (bool, error) {
	id, secret, err := parseToken(token)
	if err != nil {
		return false, nil
	}
	key := datastore.NewKey(ctx, emailVerificationKind, id, 0, nil)
	var row EmailVerification
	if err := datastore.Get(ctx, key, &row); err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return false, nil
		}
		return false, err
	}
	return verificationUsable(&row, purpose, secret, time.Now()), nil
}

func verificationUsable(row *EmailVerification, purpose string, secret []byte, now time.Time) bool {
	if row.Attempts >= maxVerificationAttempts || !row.ExpiresAt.After(now) || row.Purpose != purpose {
		return false
	}
	return tokenHashMatches(secret, row.TokenHash)
}

func EmailVerificationNext(ctx context.Context, token string) (string, error) {
	id, _, err := parseToken(token)
	if err != nil {
		return "", err
	}
	key := datastore.NewKey(ctx, emailVerificationKind, id, 0, nil)
	var row EmailVerification
	if err := datastore.Get(ctx, key, &row); err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return "", ErrInvalidToken
		}
		return "", err
	}
	return row.NextEmail, nil
}

func EmailVerificationOpen(ctx context.Context, token, purpose string) (string, error) {
	id, secret, err := parseToken(token)
	if err != nil {
		return "", ErrInvalidToken
	}
	key := datastore.NewKey(ctx, emailVerificationKind, id, 0, nil)
	var row EmailVerification
	if err := datastore.Get(ctx, key, &row); err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return "", ErrInvalidToken
		}
		return "", err
	}

	attemptsBefore := row.Attempts
	personId, action, evalErr := evaluateVerification(&row, purpose, secret, time.Now())
	switch action {
	case "update":
		if _, err := datastore.Put(ctx, key, &row); err != nil {
			return "", err
		}
	case "delete":
		if err := datastore.Delete(ctx, key); err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
			return "", err
		}
	}
	if row.Attempts > attemptsBefore {
		if err := RecordVerificationFailure(ctx, row.PersonId, row.Purpose); err != nil {
			return "", err
		}
	}
	return personId, evalErr
}

func EmailVerificationDelete(ctx context.Context, personId, purpose string) error {
	_, keys, err := PurposeVerifications(ctx, personId, purpose)
	if err != nil || len(keys) == 0 {
		return err
	}
	return datastore.DeleteMulti(ctx, keys)
}

func EmailVerificationHas(ctx context.Context, personId, purpose string) (bool, error) {
	rows, _, err := emailVerifications(ctx, personId)
	if err != nil {
		return false, err
	}
	now := time.Now()
	for _, row := range rows {
		if verificationCurrent(row, purpose, now) {
			return true, nil
		}
	}
	return false, nil
}

func verificationCurrent(row *EmailVerification, purpose string, now time.Time) bool {
	return row.Purpose == purpose && row.ExpiresAt.After(now)
}

func emailVerifications(ctx context.Context, personId string) ([]*EmailVerification, []*datastore.Key, error) {
	if personId == "" {
		return nil, nil, nil
	}
	q := datastore.NewQuery(emailVerificationKind).Filter("PersonId =", personId)
	var rows []*EmailVerification
	keys, err := q.GetAll(ctx, &rows)
	return rows, keys, err
}

// EmailVerificationsDeleteExpired removes up to limit EmailVerification rows with
// ExpiresAt <= now. It returns any TaskName values from those rows so the caller
// can DeleteTask. limit <= 0 means 200.
func EmailVerificationsDeleteExpired(ctx context.Context, now time.Time, limit int) (taskNames []string, n int, err error) {
	if limit <= 0 {
		limit = 200
	}
	q := datastore.NewQuery(emailVerificationKind).Filter("ExpiresAt <=", now).Limit(limit)
	var rows []*EmailVerification
	keys, err := q.GetAll(ctx, &rows)
	if err != nil {
		return nil, 0, err
	}
	if len(keys) == 0 {
		return nil, 0, nil
	}
	for _, row := range rows {
		if row != nil && row.TaskName != "" {
			taskNames = append(taskNames, row.TaskName)
		}
	}
	if err := datastore.DeleteMulti(ctx, keys); err != nil {
		return nil, 0, err
	}
	return taskNames, len(keys), nil
}

func ttlFor(purpose string) (time.Duration, error) {
	switch purpose {
	case PurposeRegister:
		return registerTTL, nil
	case PurposeInvite:
		return inviteTTL, nil
	case PurposeReset:
		return resetTTL, nil
	case PurposeChange:
		return changeTTL, nil
	case PurposeOTP:
		return otpTTL, nil
	case PurposeSignup:
		return signupTTL, nil
	default:
		return 0, errors.New("invalid purpose")
	}
}

// MintOTP creates a 6-digit code for App passwordless sign-in. PendingToken holds the raw code for the mail task.
func MintOTP(ctx context.Context, personId, taskName string) (string, *datastore.Key, error) {
	rows, keys, err := PurposeVerifications(ctx, personId, PurposeOTP)
	if err != nil {
		return "", nil, err
	}
	now := time.Now()
	var expired []*datastore.Key
	for i, row := range rows {
		if !row.ExpiresAt.After(now) {
			expired = append(expired, keys[i])
		}
	}
	if len(expired) > 0 {
		if err := datastore.DeleteMulti(ctx, expired); err != nil {
			return "", nil, err
		}
	}
	n, err := rand.Int(rand.Reader, big.NewInt(otpModulus))
	if err != nil {
		return "", nil, err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	sum := sha256.Sum256([]byte(code))
	id, err := model.RandomID()
	if err != nil {
		return "", nil, err
	}
	row := &EmailVerification{
		TokenHash:    hex.EncodeToString(sum[:]),
		PersonId:     personId,
		Purpose:      PurposeOTP,
		ExpiresAt:    now.Add(otpTTL),
		PendingToken: code,
		TaskName:     taskName,
	}
	key := datastore.NewKey(ctx, emailVerificationKind, id, 0, nil)
	if _, err := datastore.Put(ctx, key, row); err != nil {
		return "", nil, err
	}
	return code, key, nil
}

// ConsumeOTP checks and deletes the matching code in one transaction.
func ConsumeOTP(ctx context.Context, personId, code string) (string, error) {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return "", ErrInvalidToken
	}
	rows, keys, err := PurposeVerifications(ctx, personId, PurposeOTP)
	if err != nil {
		return "", err
	}
	now := time.Now()
	sum := sha256.Sum256([]byte(code))
	want := hex.EncodeToString(sum[:])
	var liveKey *datastore.Key
	for i, row := range rows {
		if !row.ExpiresAt.After(now) || row.TokenHash == "" {
			continue
		}
		if row.Attempts < maxVerificationAttempts && subtle.ConstantTimeCompare([]byte(row.TokenHash), []byte(want)) == 1 {
			var live EmailVerification
			key := keys[i]
			err := datastore.RunInTransaction(ctx, func(tx context.Context) error {
				if err := datastore.Get(tx, key, &live); err != nil {
					if errors.Is(err, datastore.ErrNoSuchEntity) {
						return ErrInvalidToken
					}
					return err
				}
				if !live.ExpiresAt.After(time.Now()) || live.Attempts >= maxVerificationAttempts ||
					subtle.ConstantTimeCompare([]byte(live.TokenHash), []byte(want)) != 1 {
					return ErrInvalidToken
				}
				return datastore.Delete(tx, key)
			}, nil)
			if err != nil {
				return "", err
			}
			return live.TaskName, nil
		}
		liveKey = keys[i]
	}
	if liveKey == nil {
		return "", ErrInvalidToken
	}
	if err := datastore.RunInTransaction(ctx, func(tx context.Context) error {
		var live EmailVerification
		err := datastore.Get(tx, liveKey, &live)
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return nil
		}
		if err != nil {
			return err
		}
		if live.TokenHash == "" || !live.ExpiresAt.After(time.Now()) {
			return nil
		}
		live.Attempts++
		if live.Attempts >= maxVerificationAttempts {
			return datastore.Delete(tx, liveKey)
		}
		_, err = datastore.Put(tx, liveKey, &live)
		return err
	}, nil); err != nil {
		return "", err
	}
	if err := RecordVerificationFailure(ctx, personId, PurposeOTP); err != nil {
		return "", err
	}
	return "", ErrInvalidToken
}

// MintSignupToken issues a short-lived proof after a correct OTP when the person still needs a name.
func MintSignupToken(ctx context.Context, personId string) (string, error) {
	if err := EmailVerificationDelete(ctx, personId, PurposeSignup); err != nil {
		return "", err
	}
	token, _, err := putVerification(ctx, personId, PurposeSignup, "", "", false)
	return token, err
}

func verificationSubject(personId, purpose string) string {
	return personId + "/" + purpose
}

func RecordVerificationFailure(ctx context.Context, personId, purpose string) error {
	_, err := model.RateHit(ctx, VerificationAttemptAction, verificationSubject(personId, purpose), VerificationAttemptLimit, VerificationAttemptWindow)
	return err
}

func VerificationAttemptsBlocked(ctx context.Context, personId, purpose string) (bool, error) {
	return model.RateBlocked(ctx, VerificationAttemptAction, verificationSubject(personId, purpose), VerificationAttemptLimit, VerificationAttemptWindow)
}

func ClearVerificationAttempts(ctx context.Context, personId, purpose string) error {
	return model.RateClear(ctx, VerificationAttemptAction, verificationSubject(personId, purpose))
}

func parseToken(token string) (string, []byte, error) {
	if len(token) > 256 {
		return "", nil, ErrInvalidToken
	}
	id, enc, ok := strings.Cut(token, ".")
	if !ok || len(id) != 32 || enc == "" {
		return "", nil, ErrInvalidToken
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", nil, ErrInvalidToken
	}
	secret, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil || len(secret) != 32 {
		return "", nil, ErrInvalidToken
	}
	return id, secret, nil
}

func tokenHashMatches(secret []byte, tokenHash string) bool {
	sum := sha256.Sum256(secret)
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(sum[:])), []byte(tokenHash)) == 1
}

func evaluateVerification(row *EmailVerification, purpose string, secret []byte, now time.Time) (string, string, error) {
	if row.Attempts >= maxVerificationAttempts || !row.ExpiresAt.After(now) {
		return "", "delete", ErrInvalidToken
	}
	if row.Purpose != purpose || !tokenHashMatches(secret, row.TokenHash) {
		row.Attempts++
		if row.Attempts >= maxVerificationAttempts {
			return "", "delete", ErrInvalidToken
		}
		return "", "update", ErrInvalidToken
	}
	return row.PersonId, "ok", nil
}
