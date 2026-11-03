package cache

import "time"

// DefaultTTL is the usual grant lifetime (access session and user scopes).
const DefaultTTL = 15 * time.Minute
