package model

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sort"
	"time"

	"github.com/geoct826/govig/cache"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/variables"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/appengine/v2/datastore"
)

type Session struct {
	Token         string    `datastore:"Token"`
	UserId        string    `datastore:"UserId"`
	DeviceId      string    `datastore:"DeviceId,noindex"`
	UserAgent     string    `datastore:"UserAgent,noindex"`
	GeneratedTime time.Time `datastore:"GeneratedTime"`
	ExpiresAt     time.Time `datastore:"ExpiresAt"`
	UpdatedTime   time.Time `datastore:"UpdatedTime"`
}

func SessionSave(ctx context.Context, userId, deviceId, userAgent string) (string, string, time.Time, error) {
	dbKind := "Session"

	currentTime := time.Now()
	if err := trimLiveSessions(ctx, userId, currentTime); err != nil {
		return "", "", time.Time{}, err
	}
	nonce, err := RandomID()
	if err != nil {
		return "", "", time.Time{}, err
	}
	sessionId := base64.StdEncoding.EncodeToString([]byte(userId + "/" + currentTime.Format(time.RFC3339) + "/" + nonce))
	expiresAt := currentTime.Add(variables.RefreshSessionLifetime)
	encodedToken, err := encodedSessionToken(sessionId)
	if err != nil {
		return "", "", time.Time{}, err
	}

	sessionItem := &Session{
		Token:         encodedToken,
		UserId:        userId,
		DeviceId:      deviceId,
		UserAgent:     userAgent,
		GeneratedTime: currentTime,
		ExpiresAt:     expiresAt,
		UpdatedTime:   currentTime,
	}

	if err := putByID(ctx, dbKind, sessionId, sessionItem); err != nil {
		return "", "", time.Time{}, err
	}

	return encodedToken, sessionId, expiresAt, nil
}

type SessionState int

const (
	SessionCurrent SessionState = iota
	SessionDrop
	SessionStale
	SessionUnavailable
)

var ErrSessionUnavailable = errors.New("session store unavailable")

func SessionCheck(ctx context.Context, sessionId, sessionToken string) (SessionState, error) {
	var row Session
	if err := getByID(ctx, "Session", sessionId, &row); err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return SessionDrop, nil
		}
		return SessionUnavailable, err
	}
	return classifySession(sessionId, sessionToken, &row, time.Now()), nil
}

func classifySession(sessionId, presented string, row *Session, now time.Time) SessionState {
	if row == nil || !row.ExpiresAt.After(now) {
		return SessionDrop
	}
	if presented == row.Token {
		return SessionCurrent
	}
	if sessionSecretMatches(sessionId, presented) {
		return SessionStale
	}
	return SessionDrop
}

// sessionSecretMaterial is what bcrypt sees. sessionId is base64(userId/time) and
// can exceed bcrypt's 72-byte limit when the RFC3339 stamp includes a TZ offset.
func sessionSecretMaterial(sessionId string) []byte {
	sum := sha256.Sum256([]byte(sessionId))
	return sum[:]
}

func encodedSessionToken(sessionId string) (string, error) {
	token, err := helper.CryptHash(string(sessionSecretMaterial(sessionId)), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString([]byte(token)), nil
}

func sessionSecretMatches(sessionId, presented string) bool {
	decoded, err := base64.StdEncoding.DecodeString(presented)
	if err != nil {
		return false
	}
	return bcrypt.CompareHashAndPassword(decoded, sessionSecretMaterial(sessionId)) == nil
}

func SessionUpdate(ctx context.Context, userId string, sessionId string) (string, time.Time, error) {
	dbKind := "Session"

	currentTime := time.Now()
	var existing Session
	if err := getByID(ctx, dbKind, sessionId, &existing); err != nil {
		return "", time.Time{}, err
	}
	if existing.UserId != userId || !existing.ExpiresAt.After(currentTime) {
		return "", time.Time{}, errors.New("session token does not match")
	}
	encodedToken, err := encodedSessionToken(sessionId)
	if err != nil {
		return "", time.Time{}, err
	}

	sessionItem := &Session{
		Token:         encodedToken,
		UserId:        existing.UserId,
		DeviceId:      existing.DeviceId,
		UserAgent:     existing.UserAgent,
		GeneratedTime: existing.GeneratedTime,
		ExpiresAt:     existing.ExpiresAt,
		UpdatedTime:   currentTime,
	}

	if err := putByID(ctx, dbKind, sessionId, sessionItem); err != nil {
		return "", time.Time{}, err
	}

	return encodedToken, existing.ExpiresAt, nil
}

// SessionRow is one live refresh session for listing / revoke UI.
type SessionRow struct {
	Id            string
	DeviceId      string
	UserAgent     string
	GeneratedTime time.Time
	ExpiresAt     time.Time
}

func SessionsByUserId(ctx context.Context, userId string) ([]SessionRow, error) {
	q := datastore.NewQuery("Session").Filter("UserId =", userId).Filter("ExpiresAt >", time.Now())
	var rows []*Session
	keys, err := q.GetAll(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make([]SessionRow, 0, len(rows))
	for i, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, SessionRow{
			Id:            keys[i].StringID(),
			DeviceId:      row.DeviceId,
			UserAgent:     row.UserAgent,
			GeneratedTime: row.GeneratedTime,
			ExpiresAt:     row.ExpiresAt,
		})
	}
	sort.SliceStable(out, func(a, b int) bool {
		return out[a].GeneratedTime.After(out[b].GeneratedTime)
	})
	return out, nil
}

func trimLiveSessions(ctx context.Context, userId string, now time.Time) error {
	q := datastore.NewQuery("Session").Filter("UserId =", userId)
	var rows []*Session
	keys, err := q.GetAll(ctx, &rows)
	if err != nil {
		return err
	}
	var drop []*datastore.Key
	var dropIds []string
	for _, index := range sessionTrimIndexes(rows, variables.RefreshSessionLimit, now) {
		drop = append(drop, keys[index])
		dropIds = append(dropIds, keys[index].StringID())
	}
	if len(drop) == 0 {
		return nil
	}
	if err := cache.ForgetAccessSessions(ctx, dropIds); err != nil {
		return err
	}
	return datastore.DeleteMulti(ctx, drop)
}

func sessionTrimIndexes(rows []*Session, limit int, now time.Time) []int {
	if limit < 1 {
		limit = 1
	}
	type live struct {
		at time.Time
		i  int
	}
	var open []live
	for i, row := range rows {
		if row != nil && row.ExpiresAt.After(now) {
			open = append(open, live{at: row.GeneratedTime, i: i})
		}
	}
	if len(open) < limit {
		return nil
	}
	sort.SliceStable(open, func(a, b int) bool {
		return open[a].at.Before(open[b].at)
	})
	extra := len(open) - (limit - 1)
	indexes := make([]int, extra)
	for n := 0; n < extra; n++ {
		indexes[n] = open[n].i
	}
	return indexes
}

func SessionDelete(ctx context.Context, sessionId string) error {
	if err := cache.ForgetAccessSession(ctx, sessionId); err != nil {
		return err
	}
	return deleteByID(ctx, "Session", sessionId)
}

func SessionCountByUserId(ctx context.Context, userId string) (int, error) {
	dbKind := "Session"

	q := datastore.NewQuery(dbKind).Filter("UserId =", userId).Filter("ExpiresAt >", time.Now())

	count, err := q.Count(ctx)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func SessionsDeleteByUserId(ctx context.Context, userId string) error {
	dbKind := "Session"

	q := datastore.NewQuery(dbKind).Filter("UserId =", userId).KeysOnly()
	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	ids := make([]string, len(keys))
	for i, key := range keys {
		ids[i] = key.StringID()
	}
	if err := cache.ForgetAccessSessions(ctx, ids); err != nil {
		return err
	}
	return datastore.DeleteMulti(ctx, keys)
}

// SessionsDeleteExpired removes up to limit Session rows with ExpiresAt <= now
// and drops their access grants. limit <= 0 means 200.
func SessionsDeleteExpired(ctx context.Context, now time.Time, limit int) (int, error) {
	if limit <= 0 {
		limit = 200
	}
	q := datastore.NewQuery("Session").Filter("ExpiresAt <=", now).KeysOnly().Limit(limit)
	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return 0, err
	}
	if len(keys) == 0 {
		return 0, nil
	}
	ids := make([]string, len(keys))
	for i, key := range keys {
		ids[i] = key.StringID()
	}
	if err := cache.ForgetAccessSessions(ctx, ids); err != nil {
		return 0, err
	}
	if err := datastore.DeleteMulti(ctx, keys); err != nil {
		return 0, err
	}
	return len(keys), nil
}
