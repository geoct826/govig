package model

import (
	"context"
	"log"
	"strings"

	"backend/helper"

	"google.golang.org/appengine/v2/datastore"
)

type User struct {
	Id       string `datastore:"ID"`
	UserName string `datastore:"UserName"`
	UserId   string `datastore:"UserId"`
	PersonId string `datastore:"PersonId"`
}

func UserNameSave(ctx context.Context, userName string, personId string) (string, error) {
	dbKind := "User"

	id := helper.FNVHash(userName)

	UserItem := &User{
		Id:       id + "-" + personId,
		UserName: userName,
		UserId:   id,
		PersonId: personId,
	}

	key := datastore.NewKey(ctx, dbKind, UserItem.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, UserItem); err != nil {
		return "", err
	}

	return id, nil
}

func UserGetIdFromUserName(ctx context.Context, userName string) (string, error) {
	dbKind := "User"
	q := datastore.NewQuery(dbKind).Filter("UserName =", userName).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return "", err
	}

	if len(keys) == 0 {
		return "", nil
	}

	log.Println("keys[0].StringID(): " + keys[0].StringID())
	parts := strings.Split(keys[0].StringID(), "-")
	log.Println("parts[0]: " + parts[0])
	log.Println("parts[1]: " + parts[1])
	return parts[0], nil
}

func UserPersonIdCheck(ctx context.Context, personId string) (bool, error) {
	dbKind := "User"
	q := datastore.NewQuery(dbKind).Filter("PersonId =", personId).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return false, err
	}

	if len(keys) == 0 {
		return false, nil
	}

	return true, nil
}

func UserGetPersonIdFromUserId(ctx context.Context, userId string) (string, error) {
	dbKind := "User"
	q := datastore.NewQuery(dbKind).Filter("UserId =", userId).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return "", err
	}

	if len(keys) == 0 {
		return "", nil
	}

	parts := strings.Split(keys[0].StringID(), "-")
	return parts[1], nil
}

func UserGetUserNameFromPersonId(ctx context.Context, personId string) (*User, error) {
	dbKind := "User"
	q := datastore.NewQuery(dbKind).Filter("PersonId =", personId)

	var users []*User

	_, err := q.GetAll(ctx, &users)

	if err != nil {
		return nil, err
	}

	if len(users) == 0 {
		return nil, nil
	}

	return users[0], nil
}
