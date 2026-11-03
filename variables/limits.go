package variables

import "time"

// Access JWT lifetime. Memcache holds the per-session grant so sign-out can
// revoke before expiry without a Datastore hit on every request.
var AccessTokenLifetime = 15 * time.Minute

// Refresh sessions. Lifetime is measured from creation and does not move on refresh.
var (
	RefreshSessionLifetime = 7 * 24 * time.Hour
	RefreshSessionLimit    = 5
)

// Collection pages. A missing or non-positive limit uses the default. A larger limit is cut to the max.
var (
	PageLimitDefault = 25
	PageLimitMax     = 100
)
