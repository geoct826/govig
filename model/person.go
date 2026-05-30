package model

import (
	"context"
	"time"

	"google.golang.org/appengine/v2/datastore"
)

type Person struct {
	Id          string `datastore:"ID"`
	Email       string `datastore:"Email"`
	FirstName   string `datastore:"FirstName"`
	LastName    string `datastore:"LastName"`
	Validated   bool   `datastore:"Validated"`
	CreatedTime string `datastore:"CreatedTime"`
	UpdatedTime string `datastore:"UpdatedTime"`
}

func PersonSave(ctx context.Context, person *Person) error {
	dbKind := "Person"

	currentTime := time.Now().Format(time.RFC3339)

	person.UpdatedTime = currentTime

	key := datastore.NewKey(ctx, dbKind, person.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, person); err != nil {
		return err
	}

	return nil
}

func PersonEmailCheck(ctx context.Context, email string) (string, error) {
	dbKind := "Person"

	q := datastore.NewQuery(dbKind).Filter("Email =", email).KeysOnly()

	keys, err := q.GetAll(ctx, nil)
	if err != nil {
		return "", err
	}

	if len(keys) == 0 {
		return "", nil
	}

	return keys[0].StringID(), nil
}

func PersonGet(ctx context.Context, personId string) (*Person, error) {
	dbKind := "Person"

	key := datastore.NewKey(ctx, dbKind, personId, 0, nil)

	var person Person

	if err := datastore.Get(ctx, key, &person); err != nil {
		return nil, err
	}

	return &person, nil
}

func PersonsGetAll(ctx context.Context) ([]*Person, error) {
	dbKind := "Person"
	q := datastore.NewQuery(dbKind)

	var persons []*Person
	_, err := q.GetAll(ctx, &persons)
	return persons, err
}
