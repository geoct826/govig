package model

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"google.golang.org/appengine/v2/datastore"
)

const rateCounterKind = "RateCounter"

type rateCounter struct {
	Count       int       `datastore:"Count"`
	WindowStart time.Time `datastore:"WindowStart"`
}

func rateArgsError(action, subject string, limit int, window time.Duration) error {
	if action == "" || subject == "" || limit < 1 || window <= 0 {
		return errors.New("rate limit unavailable")
	}
	return nil
}

func RateHit(ctx context.Context, action, subject string, limit int, window time.Duration) (bool, error) {
	if err := rateArgsError(action, subject, limit, window); err != nil {
		return false, err
	}
	var allowed bool
	err := datastore.RunInTransaction(ctx, func(tc context.Context) error {
		key := rateCounterKey(tc, action, subject)
		var row rateCounter
		err := datastore.Get(tc, key, &row)
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			err = nil
		}
		if err != nil {
			return err
		}
		next, ok := advanceCounter(row, time.Now(), window, limit)
		if next.Count != row.Count || !next.WindowStart.Equal(row.WindowStart) {
			if _, err := datastore.Put(tc, key, &next); err != nil {
				return err
			}
		}
		allowed = ok
		return nil
	}, nil)
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func RateBlocked(ctx context.Context, action, subject string, limit int, window time.Duration) (bool, error) {
	if err := rateArgsError(action, subject, limit, window); err != nil {
		return false, err
	}
	var row rateCounter
	err := datastore.Get(ctx, rateCounterKey(ctx, action, subject), &row)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	return counterBlocked(row, time.Now(), window, limit), nil
}

func RateClear(ctx context.Context, action, subject string) error {
	if err := rateArgsError(action, subject, 1, time.Nanosecond); err != nil {
		return err
	}
	err := datastore.Delete(ctx, rateCounterKey(ctx, action, subject))
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil
	}
	return err
}

func rateCounterKey(ctx context.Context, action, subject string) *datastore.Key {
	sum := sha256.Sum256([]byte(subject))
	return datastore.NewKey(ctx, rateCounterKind, action+"/"+hex.EncodeToString(sum[:]), 0, nil)
}

func windowOpen(counter rateCounter, now time.Time, window time.Duration) bool {
	return !counter.WindowStart.IsZero() && now.Before(counter.WindowStart.Add(window))
}

func advanceCounter(counter rateCounter, now time.Time, window time.Duration, limit int) (rateCounter, bool) {
	if !windowOpen(counter, now, window) {
		return rateCounter{Count: 1, WindowStart: now}, true
	}
	if counter.Count >= limit {
		return counter, false
	}
	counter.Count++
	return counter, true
}

func counterBlocked(counter rateCounter, now time.Time, window time.Duration, limit int) bool {
	if !windowOpen(counter, now, window) {
		return false
	}
	return counter.Count >= limit
}
