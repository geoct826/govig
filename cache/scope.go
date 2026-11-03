package cache

import (
	"context"
	"strings"
	"time"
)

const userScopesPrefix = "scope:user:"

// UserScopesKey is the memcache key for one user's scope list.
func UserScopesKey(userId string) string {
	return userScopesPrefix + userId
}

// UserScopes returns the cached "model:permission" lines for userId.
func UserScopes(ctx context.Context, userId string) ([]string, bool, error) {
	if userId == "" {
		return nil, false, nil
	}
	raw, ok, err := Get(ctx, UserScopesKey(userId))
	if err != nil || !ok {
		return nil, ok, err
	}
	if raw == "" {
		return []string{}, true, nil
	}
	return strings.Split(raw, "\n"), true, nil
}

// PutUserScopes stores the scope list for userId until expiration.
func PutUserScopes(ctx context.Context, userId string, scopes []string, expiration time.Duration) error {
	if userId == "" {
		return nil
	}
	return Set(ctx, UserScopesKey(userId), strings.Join(scopes, "\n"), expiration)
}

// ForgetUserScopes drops the cached list after a grant change.
func ForgetUserScopes(ctx context.Context, userId string) error {
	if userId == "" {
		return nil
	}
	return Delete(ctx, UserScopesKey(userId))
}
