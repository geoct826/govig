package store

import (
	"context"
	"errors"

	"github.com/geoct826/govig/helper"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/appengine/v2/datastore"
)

const shibbolethKind = "Shibboleth"

type Shibboleth struct {
	Challenge string `datastore:"Challenge"`
}

func shibbolethKey(ctx context.Context, userId string) *datastore.Key {
	return datastore.NewKey(ctx, shibbolethKind, helper.FNVHash(userId), 0, nil)
}

func loadShibboleth(ctx context.Context, userId string) (*Shibboleth, error) {
	var row Shibboleth
	if err := datastore.Get(ctx, shibbolethKey(ctx, userId), &row); err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func ShibbolethDelete(ctx context.Context, userId string) error {
	err := datastore.Delete(ctx, shibbolethKey(ctx, userId))
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil
	}
	return err
}

func ShibbolethSave(ctx context.Context, userId string, challenge string) (string, error) {
	hash, err := helper.CryptHash(challenge, PasswordBcryptCost)
	if err != nil {
		return "", err
	}
	if err := ShibbolethSaveHash(ctx, userId, hash); err != nil {
		return "", err
	}
	return userId, nil
}

func ShibbolethSaveHash(ctx context.Context, userId, hash string) error {
	if hash == "" {
		return errors.New("password hash missing")
	}
	_, err := datastore.Put(ctx, shibbolethKey(ctx, userId), &Shibboleth{Challenge: hash})
	return err
}

func ShibbolethExists(ctx context.Context, userId string) (bool, error) {
	row, err := loadShibboleth(ctx, userId)
	if err != nil {
		return false, err
	}
	return row != nil && row.Challenge != "", nil
}

func ShibbolethCheck(ctx context.Context, userId string, challenge string) (bool, error) {
	row, err := loadShibboleth(ctx, userId)
	if err != nil || row == nil {
		return false, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(row.Challenge), []byte(challenge)); err != nil {
		return false, nil
	}
	return true, nil
}
