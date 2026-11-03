package cache

import (
	"context"
	"time"
)

const accessSessionPrefix = "access:session:"

// AccessSessionKey is the memcache key for one refresh session's access grant.
func AccessSessionKey(sessionId string) string {
	return accessSessionPrefix + sessionId
}

// PutAccessSession marks sessionId as allowed for access JWTs until expiration.
// Value is the user id so a stolen session id cannot be paired with another user.
func PutAccessSession(ctx context.Context, sessionId, userId string, expiration time.Duration) error {
	if sessionId == "" || userId == "" {
		return nil
	}
	return Set(ctx, AccessSessionKey(sessionId), userId, expiration)
}

// AccessSessionAlive reports whether sessionId is still granted for userId.
// A miss is false (caller may refresh). A store error is returned.
func AccessSessionAlive(ctx context.Context, sessionId, userId string) (bool, error) {
	if sessionId == "" || userId == "" {
		return false, nil
	}
	got, ok, err := Get(ctx, AccessSessionKey(sessionId))
	if err != nil || !ok {
		return false, err
	}
	return got == userId, nil
}

// ForgetAccessSession drops one session's access grant (this device sign-out).
func ForgetAccessSession(ctx context.Context, sessionId string) error {
	if sessionId == "" {
		return nil
	}
	return Delete(ctx, AccessSessionKey(sessionId))
}

// ForgetAccessSessions drops many sessions (sign out all devices, trim).
func ForgetAccessSessions(ctx context.Context, sessionIds []string) error {
	keys := make([]string, 0, len(sessionIds))
	for _, id := range sessionIds {
		if id != "" {
			keys = append(keys, AccessSessionKey(id))
		}
	}
	return DeleteMulti(ctx, keys)
}
