package model

import (
	"context"
	"errors"
	"net/mail"
	"strings"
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

// emailAddress is the unique claim for one normalized address. Its key name is
// that address. Datastore does not make the Person.Email property unique.
type emailAddress struct {
	PersonId string `datastore:"PersonId,noindex"`
}

// EmailClaimPrototype returns the EmailAddress entity. cmd/govig compares its
// datastore tags with the cloud CLI copy.
func EmailClaimPrototype() any { return emailAddress{} }

var ErrEmailTaken = errors.New("email taken")

const (
	personKind = "Person"
	emailKind  = "EmailAddress"
)

func NormalizeEmail(email string) (string, error) {
	parsed, err := mail.ParseAddress(strings.TrimSpace(email))
	if err != nil || parsed.Address == "" || strings.ContainsAny(parsed.Address, " \t") {
		return "", errors.New("invalid email")
	}
	return strings.ToLower(parsed.Address), nil
}

func PersonSave(ctx context.Context, person *Person) error {
	return datastore.RunInTransaction(ctx, func(tx context.Context) error {
		key := datastore.NewKey(tx, personKind, person.Id, 0, nil)
		var existing Person
		err := datastore.Get(tx, key, &existing)
		if err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
			return err
		}
		if err == nil {
			person.Email = existing.Email
		}
		email, err := NormalizeEmail(person.Email)
		if err != nil {
			return err
		}
		person.Email = email
		person.UpdatedTime = time.Now().Format(time.RFC3339)
		if err := claimEmail(tx, email, person.Id); err != nil {
			return err
		}
		_, err = datastore.Put(tx, key, person)
		return err
	}, &datastore.TransactionOptions{XG: true})
}

func PersonSaveEmail(ctx context.Context, person *Person, email string) error {
	email, err := NormalizeEmail(email)
	if err != nil {
		return err
	}
	return datastore.RunInTransaction(ctx, func(tx context.Context) error {
		key := datastore.NewKey(tx, personKind, person.Id, 0, nil)
		var existing Person
		if err := datastore.Get(tx, key, &existing); err != nil {
			return err
		}
		if existing.Email != email {
			if err := releaseEmail(tx, existing.Email, person.Id); err != nil {
				return err
			}
		}
		if err := claimEmail(tx, email, person.Id); err != nil {
			return err
		}
		person.Email = email
		person.UpdatedTime = time.Now().Format(time.RFC3339)
		_, err := datastore.Put(tx, key, person)
		return err
	}, &datastore.TransactionOptions{XG: true})
}

func PersonDelete(ctx context.Context, personId string) error {
	return datastore.RunInTransaction(ctx, func(tx context.Context) error {
		key := datastore.NewKey(tx, personKind, personId, 0, nil)
		var person Person
		err := datastore.Get(tx, key, &person)
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := releaseEmail(tx, person.Email, personId); err != nil {
			return err
		}
		return datastore.Delete(tx, key)
	}, &datastore.TransactionOptions{XG: true})
}

func claimEmail(ctx context.Context, email, personId string) error {
	key := datastore.NewKey(ctx, emailKind, email, 0, nil)
	var claim emailAddress
	err := datastore.Get(ctx, key, &claim)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		_, err = datastore.Put(ctx, key, &emailAddress{PersonId: personId})
		return err
	}
	if err != nil {
		return err
	}
	if claim.PersonId != personId {
		return ErrEmailTaken
	}
	return nil
}

func releaseEmail(ctx context.Context, email, personId string) error {
	if email == "" {
		return nil
	}
	key := datastore.NewKey(ctx, emailKind, email, 0, nil)
	var claim emailAddress
	err := datastore.Get(ctx, key, &claim)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil
	}
	if err != nil {
		return err
	}
	if claim.PersonId != personId {
		return nil
	}
	return datastore.Delete(ctx, key)
}

func PersonEmailCheck(ctx context.Context, email string) (string, error) {
	var claim emailAddress
	err := datastore.Get(ctx, datastore.NewKey(ctx, emailKind, email, 0, nil), &claim)
	if err == nil {
		return claim.PersonId, nil
	}
	if !errors.Is(err, datastore.ErrNoSuchEntity) {
		return "", err
	}
	keys, err := datastore.NewQuery(personKind).Filter("Email =", email).KeysOnly().GetAll(ctx, nil)
	if err != nil {
		return "", err
	}
	if len(keys) == 0 {
		return "", nil
	}
	return keys[0].StringID(), nil
}

func PersonGet(ctx context.Context, personId string) (*Person, error) {
	var person Person
	if err := getByID(ctx, personKind, personId, &person); err != nil {
		return nil, err
	}
	return &person, nil
}

// PersonsPage returns one page of Person, ordered by email and then key.
// next is empty when this page is the last.
func PersonsPage(ctx context.Context, limit int, cursor string) ([]*Person, string, error) {
	q := datastore.NewQuery(personKind).Order("Email").Order("__key__")
	q, limit, err := ApplyPage(q, limit, cursor)
	if err != nil {
		return nil, "", err
	}
	return ReadPage[Person](q.Run(ctx), limit)
}
