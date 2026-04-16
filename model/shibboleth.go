package model

import (
	"context"

	"backend/helper"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/appengine/v2/datastore"
)

type Shibboleth struct {
	Challenge string `datastore:"Challenge"`
}

func ShibbolethSave(ctx context.Context, userId string, challenge string) (string, error) {
	dbKind := "Shibboleth"

	//hUserId := helper.FNVHash(userId)
	hChallenge := helper.CryptHash(challenge)

	shibbolethItem := &Shibboleth{
		Challenge: hChallenge,
	}

	key := datastore.NewKey(ctx, dbKind, userId, 0, nil)

	if _, err := datastore.Put(ctx, key, shibbolethItem); err != nil {
		return "", err
	}

	return userId, nil
}

func ShibbolethCheck(ctx context.Context, userId string, challenge string) (bool, error) {
	dbKind := "Shibboleth"

	//hUserId := helper.FNVHash(userId)
	key := datastore.NewKey(ctx, dbKind, userId, 0, nil)

	var shibboleth Shibboleth

	if err := datastore.Get(ctx, key, &shibboleth); err != nil {
		return false, err
	}

	err := bcrypt.CompareHashAndPassword([]byte(shibboleth.Challenge), []byte(challenge))
	if err != nil {
		return false, nil
	}
	return true, nil
}
