package model

import (
	"backend/helper"
	"context"
	"errors"
	"time"

	"google.golang.org/appengine/v2/datastore"
)

type EmailVerification struct {
	Id            string `datastore:"Id"`
	Code          string `datastore:"Code"`
	PersonId      string `datastore:"PersonId"`
	GeneratedTime string `datastore:"GeneratedTime"`
}

func EmailVerificationCreate(ctx context.Context, personId string) (string, string, error) {
	dbKind := "EmailVerification"

	randomCode, err := helper.RandomCode(12)
	if err != nil {
		return "", "", err
	}

	codeId := string([]rune(randomCode)[:6])

	emailVerification := &EmailVerification{
		Id:            codeId + personId,
		Code:          string([]rune(randomCode)[6:]),
		PersonId:      personId,
		GeneratedTime: time.Now().Format(time.RFC3339),
	}

	key := datastore.NewKey(ctx, dbKind, emailVerification.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, emailVerification); err != nil {
		return "", "", err
	}

	return codeId, emailVerification.Code, nil
}

func EmailVerificationCheck(ctx context.Context, id, code string) (string, error) {
	dbKind := "EmailVerification"

	q := datastore.NewQuery(dbKind).Filter("Code =", code).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return "", err
	}

	if len(keys) == 0 {
		return "", errors.New("code not found")
	}

	keyString := keys[0].StringID()
	if id != string([]rune(keyString)[:6]) {
		return "", errors.New("invalid code")
	}

	return string([]rune(keyString)[6:]), nil
}

func EmailVerificationDelete(ctx context.Context, personId string) error {
	dbKind := "EmailVerification"

	q := datastore.NewQuery(dbKind).Filter("PersonId =", personId).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return err
	}

	if len(keys) == 0 {
		return nil
	}

	if err := datastore.DeleteMulti(ctx, keys); err != nil {
		return err
	}

	return nil
}
