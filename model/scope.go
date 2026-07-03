package model

import (
	"backend/helper"
	"context"

	"google.golang.org/appengine/v2/datastore"
)

type Scope struct {
	Id         string `datastore:"ID"`
	UserId     string `datastore:"UserId"`
	Model      string `datastore:"Model"`
	Permission int32  `datastore:"Permission"`
}

func ScopeSave(ctx context.Context, userId, model string, permission int32) error {
	dbKind := "Scope"

	scopeItem := &Scope{
		Id:         helper.FNVHash(userId + "-" + model),
		UserId:     userId,
		Model:      model,
		Permission: permission,
	}

	key := datastore.NewKey(ctx, dbKind, scopeItem.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, scopeItem); err != nil {
		return err
	}

	return nil
}

func ScopesGetFromUserId(ctx context.Context, userId string) ([]string, error) {
	dbKind := "Scope"
	q := datastore.NewQuery(dbKind).Filter("UserId =", userId)

	var scopes []*Scope
	_, err := q.GetAll(ctx, &scopes)

	scopeList := []string{}
	for _, scope := range scopes {
		if scope.Permission > 0 {
			scopeList = append(scopeList, scope.Model+":"+helper.Itoa32(scope.Permission))
		}
	}

	if err != nil {
		return nil, err
	}

	return scopeList, nil
}
