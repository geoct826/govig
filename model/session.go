package model

import (
	"context"
	"encoding/base64"
	"errors"
	"time"

	"backend/helper"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/appengine/v2/datastore"
)

type Session struct {
	Token         string `datastore:"Token"`
	UserId        string `datastore:"UserId"`
	GeneratedTime string `datastore:"GeneratedTime"`
	UpdatedTime   string `datastore:"UpdatedTime"`
}

func SessionSave(ctx context.Context, userId string) (string, string, error) {
	dbKind := "Session"

	currentTime := time.Now().Format(time.RFC3339)
	sessionId := base64.StdEncoding.EncodeToString([]byte(userId + "/" + currentTime))
	token := helper.CryptHash(sessionId)
	encodedToken := base64.StdEncoding.EncodeToString([]byte(token))

	sessionItem := &Session{
		Token:         encodedToken,
		UserId:        userId,
		GeneratedTime: currentTime,
		UpdatedTime:   currentTime,
	}

	key := datastore.NewKey(ctx, dbKind, sessionId, 0, nil)

	if _, err := datastore.Put(ctx, key, sessionItem); err != nil {
		return "", "", err
	}

	return encodedToken, sessionId, nil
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

	q := datastore.NewQuery(dbKind).Filter("Token =", sessionToken).KeysOnly()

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

func SessionUpdate(ctx context.Context, userId, generatedTime, sessionId string) (string, error) {
	dbKind := "Session"

	currentTime := time.Now().Format(time.RFC3339)
	newToken := helper.CryptHash(sessionId)

	encodedToken := base64.StdEncoding.EncodeToString([]byte(newToken))

	sessionItem := &Session{
		Token:         encodedToken,
		UserId:        userId,
		GeneratedTime: generatedTime,
		UpdatedTime:   currentTime,
	}

	key := datastore.NewKey(ctx, dbKind, sessionId, 0, nil)

	if _, err := datastore.Put(ctx, key, sessionItem); err != nil {
		return "", err
	}

	return encodedToken, nil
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
