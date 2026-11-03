// Package cache is the shared App Engine memcache layer.
// Namespaced keys keep access sessions, and later scopes, from colliding.
package cache

import (
	"context"
	"errors"
	"time"

	"google.golang.org/appengine/v2"
	"google.golang.org/appengine/v2/memcache"
)

// Get returns the string value and whether it was present.
func Get(ctx context.Context, key string) (string, bool, error) {
	item, err := memcache.Get(ctx, key)
	if errors.Is(err, memcache.ErrCacheMiss) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(item.Value), true, nil
}

// Set stores value until expiration. A zero expiration means no TTL.
func Set(ctx context.Context, key, value string, expiration time.Duration) error {
	return memcache.Set(ctx, &memcache.Item{
		Key:        key,
		Value:      []byte(value),
		Expiration: expiration,
	})
}

// Delete removes key. A miss is not an error.
func Delete(ctx context.Context, key string) error {
	err := memcache.Delete(ctx, key)
	if errors.Is(err, memcache.ErrCacheMiss) {
		return nil
	}
	return err
}

// DeleteMulti removes keys. Misses are ignored.
func DeleteMulti(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	err := memcache.DeleteMulti(ctx, keys)
	if err == nil {
		return nil
	}
	multi, ok := err.(appengine.MultiError)
	if !ok {
		return err
	}
	for _, item := range multi {
		if item != nil && !errors.Is(item, memcache.ErrCacheMiss) {
			return item
		}
	}
	return nil
}
