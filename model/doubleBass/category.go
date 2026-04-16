package doublebass

import (
	"context"
	"errors"

	"backend/helper"

	"google.golang.org/appengine/v2/datastore"
)

type Category struct {
	Id             string `datastore:"Id"`
	Slug           string `datastore:"Slug"`
	InstrumentSlug string `datastore:"InstrumentSlug"`
	Name           string `datastore:"Name"`
	Icon           string `datastore:"Icon"`
	Color          string `datastore:"Color"`
}

func CategorySave(ctx context.Context, category *Category) (string, error) {
	dbKind := "DBCategory"

	id := helper.FNVHash(category.InstrumentSlug + "." + category.Slug)

	category.Id = id

	key := datastore.NewKey(ctx, dbKind, category.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, category); err != nil {
		return "", err
	}

	return id, nil
}

func CategoryGetById(ctx context.Context, categoryId string) (*Category, error) {
	dbKind := "DBCategory"
	q := datastore.NewQuery(dbKind).Filter("Id =", categoryId)

	var categories []*Category
	_, err := q.GetAll(ctx, &categories)
	if err != nil {
		return nil, err
	}

	if len(categories) == 0 {
		return nil, errors.New(categoryId + " category not found")
	}

	return categories[0], nil
}

func CategoryGetAll(ctx context.Context) ([]*Category, error) {
	dbKind := "DBCategory"
	q := datastore.NewQuery(dbKind)

	var categories []*Category
	_, err := q.GetAll(ctx, &categories)
	if err != nil {
		return nil, err
	}

	return categories, nil
}

func CategoryGetAllByInstrumentSlug(ctx context.Context, instrumentSlug string) ([]*Category, error) {
	dbKind := "DBCategory"
	q := datastore.NewQuery(dbKind).Filter("InstrumentSlug =", instrumentSlug)

	var categories []*Category
	_, err := q.GetAll(ctx, &categories)
	if err != nil {
		return nil, err
	}

	return categories, nil
}
