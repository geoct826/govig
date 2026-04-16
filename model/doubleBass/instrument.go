package doublebass

import (
	"context"

	"backend/helper"

	"google.golang.org/appengine/v2/datastore"
)

type Instrument struct {
	Id   string `datastore:"Id"`
	Slug string `datastore:"Slug"`
	Name string `datastore:"Name"`
}

func InstrumentSave(ctx context.Context, instrument *Instrument) (string, error) {
	dbKind := "DBInstrument"

	id := helper.FNVHash(instrument.Slug)

	instrument.Id = id

	key := datastore.NewKey(ctx, dbKind, instrument.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, instrument); err != nil {
		return "", err
	}

	return id, nil
}

func InstrumentGetAll(ctx context.Context) ([]*Instrument, error) {
	dbKind := "DBInstrument"
	q := datastore.NewQuery(dbKind)

	var instruments []*Instrument
	_, err := q.GetAll(ctx, &instruments)
	if err != nil {
		return nil, err
	}

	return instruments, nil
}
