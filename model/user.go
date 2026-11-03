package model

import (
	"context"
	"errors"

	"google.golang.org/appengine/v2"
	"google.golang.org/appengine/v2/datastore"
)

const userKind = "User"

type User struct {
	Id       string `datastore:"ID"`
	UserId   string `datastore:"UserId"`
	PersonId string `datastore:"PersonId"`
}

func userKeyName(personId string) string {
	return personId + "-" + personId
}

func UserSave(ctx context.Context, personId string) (string, error) {
	item := &User{
		Id:       userKeyName(personId),
		UserId:   personId,
		PersonId: personId,
	}

	if err := putByID(ctx, userKind, item.Id, item); err != nil {
		return "", err
	}
	return personId, nil
}

func UserPersonIdCheck(ctx context.Context, personId string) (bool, error) {
	q := datastore.NewQuery(userKind).Filter("PersonId =", personId).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return false, err
	}
	return len(keys) > 0, nil
}

func UserGetPersonIdFromUserId(ctx context.Context, userId string) (string, error) {
	q := datastore.NewQuery(userKind).Filter("UserId =", userId)

	var users []*User
	if _, err := q.GetAll(ctx, &users); err != nil {
		return "", err
	}
	if len(users) == 0 || users[0] == nil {
		return "", nil
	}
	return users[0].PersonId, nil
}

func UserDelete(ctx context.Context, personId string) error {
	q := datastore.NewQuery(userKind).Filter("PersonId =", personId).KeysOnly()
	keys, err := q.GetAll(ctx, nil)
	if err != nil || len(keys) == 0 {
		return err
	}
	return datastore.DeleteMulti(ctx, keys)
}

// UsersByPersonId loads the User rows for a page of person ids in one GetMulti.
// The result lines up with personIds. A person with no User row gets an empty string.
func UsersByPersonId(ctx context.Context, personIds []string) ([]string, error) {
	userIds := make([]string, len(personIds))
	if len(personIds) == 0 {
		return userIds, nil
	}
	keys := make([]*datastore.Key, len(personIds))
	for i, personId := range personIds {
		keys[i] = keyByID(ctx, userKind, userKeyName(personId))
	}
	users := make([]*User, len(personIds))
	if err := missingEntities(datastore.GetMulti(ctx, keys, users)); err != nil {
		return nil, err
	}
	for i, user := range users {
		if user != nil {
			userIds[i] = user.UserId
		}
	}
	return userIds, nil
}

func missingEntities(err error) error {
	if err == nil {
		return nil
	}
	multi, ok := err.(appengine.MultiError)
	if !ok {
		return err
	}
	for _, item := range multi {
		if item != nil && !errors.Is(item, datastore.ErrNoSuchEntity) {
			return item
		}
	}
	return nil
}

func UserGetByPersonId(ctx context.Context, personId string) (*User, error) {
	q := datastore.NewQuery(userKind).Filter("PersonId =", personId)

	var users []*User
	if _, err := q.GetAll(ctx, &users); err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, nil
	}
	return users[0], nil
}
