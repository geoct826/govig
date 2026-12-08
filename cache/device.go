package cache

import (
	"context"
	"strconv"
	"time"
)

const (
	deviceMintLimitGlobalKey = "device:mint-limit:global"
	// DeviceMintOverrideTTL is how long an admin mint-limit raise lasts.
	DeviceMintOverrideTTL = 4 * time.Hour
)

// DeviceMintLimitOverrideKey is the memcache key for the global mint override.
func DeviceMintLimitOverrideKey() string {
	return deviceMintLimitGlobalKey
}

// GetDeviceMintLimitOverride returns the raised mint limit when an override is
// cached. A miss means callers should use the config default (no Datastore).
func GetDeviceMintLimitOverride(ctx context.Context) (limit int, ok bool, err error) {
	raw, hit, err := Get(ctx, DeviceMintLimitOverrideKey())
	if err != nil || !hit {
		return 0, false, err
	}
	n, convErr := strconv.Atoi(raw)
	if convErr != nil || n < 1 {
		_ = Delete(ctx, DeviceMintLimitOverrideKey())
		return 0, false, nil
	}
	return n, true, nil
}

// SetDeviceMintLimitOverride stores a temporary mint IP limit. TTL is fixed.
func SetDeviceMintLimitOverride(ctx context.Context, limit int) error {
	if limit < 1 {
		return nil
	}
	return Set(ctx, DeviceMintLimitOverrideKey(), strconv.Itoa(limit), DeviceMintOverrideTTL)
}

// ClearDeviceMintLimitOverride drops the temporary raise.
func ClearDeviceMintLimitOverride(ctx context.Context) error {
	return Delete(ctx, DeviceMintLimitOverrideKey())
}
