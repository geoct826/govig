package model

import (
	"context"
	"encoding/base64"
	"errors"
	"time"
	"log"
	"backend/helper"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/appengine/v2/datastore"
)

const REFRESH_TOKEN_EXPIRATION_HOURS = 168

type Session struct {
	Token         string    `datastore:"Token"`
	UserId        string    `datastore:"UserId"`
	GeneratedTime time.Time `datastore:"GeneratedTime"`
	ExpiresAt     time.Time `datastore:"ExpiresAt"`
	UpdatedTime   time.Time `datastore:"UpdatedTime"`
}

func SessionSave(ctx context.Context, userId string) (string, string, time.Time, error) {
	dbKind := "Session"

	currentTime := time.Now()
	sessionId := base64.StdEncoding.EncodeToString([]byte(userId + "/" + currentTime.Format(time.RFC3339)))
	expiresAt := currentTime.Add(REFRESH_TOKEN_EXPIRATION_HOURS * time.Hour)
	token := helper.CryptHash(sessionId)
	encodedToken := base64.StdEncoding.EncodeToString([]byte(token))

	sessionItem := &Session{
		Token:         encodedToken,
		UserId:        userId,
		GeneratedTime: currentTime,
		ExpiresAt:     expiresAt,
		UpdatedTime:   currentTime,
	}

	key := datastore.NewKey(ctx, dbKind, sessionId, 0, nil)

	if _, err := datastore.Put(ctx, key, sessionItem); err != nil {
		return "", "", time.Time{}, err
	}

	return encodedToken, sessionId, expiresAt, nil
}

func SessionCheck(ctx context.Context, sessionId, sessionToken string) error {
	dbKind := "Session"

	decodedSessionToken, err := base64.StdEncoding.DecodeString(sessionToken)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword(decodedSessionToken, []byte(sessionId))
	if err != nil {
		return err
	}

	q := datastore.NewQuery(dbKind).Filter("Token =", sessionToken).Filter("ExpiresAt >", time.Now()).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return err
	}

	if len(keys) == 0 {
		return errors.New("no sessions found for user id")
	}

	for _, key := range keys {
		if key.StringID() == sessionId {
			return nil
		}
	}

	return errors.New("session token does not match")
}

func SessionUpdate(ctx context.Context, userId string, generatedTime time.Time, sessionId string) (string, time.Time, error) {
	dbKind := "Session"

	currentTime := time.Now()
	expiresAt := currentTime.Add(REFRESH_TOKEN_EXPIRATION_HOURS * time.Hour)
	newToken := helper.CryptHash(sessionId)

	encodedToken := base64.StdEncoding.EncodeToString([]byte(newToken))

	sessionItem := &Session{
		Token:         encodedToken,
		UserId:        userId,
		GeneratedTime: generatedTime,
		ExpiresAt:     expiresAt,
		UpdatedTime:   currentTime,
	}

	key := datastore.NewKey(ctx, dbKind, sessionId, 0, nil)

	if _, err := datastore.Put(ctx, key, sessionItem); err != nil {
		return "", time.Time{}, err
	}

	return encodedToken, expiresAt, nil
}

func SessionDelete(ctx context.Context, sessionId string) error {
	dbKind := "Session"

	// Create a datastore key from the sessionKey string ID
	key := datastore.NewKey(ctx, dbKind, sessionId, 0, nil)

	// Delete the entity
	if err := datastore.Delete(ctx, key); err != nil {
		return err
	}

	return nil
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
	log.Println("query: ", q)

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return err
	}

	log.Println("keys: ", keys)

	if len(keys) == 0 {
		log.Println("no sessions found for user id: ", userId)
		return nil
	}

	log.Println("deleting sessions for user id: ", userId)

	err = datastore.DeleteMulti(ctx, keys)
	if err != nil {
		return err
	}

	return nil
}	
