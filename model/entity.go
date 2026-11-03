package model

import (
	"context"

	"google.golang.org/appengine/v2/datastore"
)

// String-id entities share these. Timestamps and transactions stay in each *Save.

func keyByID(ctx context.Context, kind, id string) *datastore.Key {
	return datastore.NewKey(ctx, kind, id, 0, nil)
}

func putByID(ctx context.Context, kind, id string, dst any) error {
	_, err := datastore.Put(ctx, keyByID(ctx, kind, id), dst)
	return err
}

func getByID(ctx context.Context, kind, id string, dst any) error {
	return datastore.Get(ctx, keyByID(ctx, kind, id), dst)
}

func deleteByID(ctx context.Context, kind, id string) error {
	return datastore.Delete(ctx, keyByID(ctx, kind, id))
}
