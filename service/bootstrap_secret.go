package service

import (
	"os"
	"strings"
	"sync"
)

const (
	// BootstrapSecretHeader is the local-only header for /_local/bootstrap-admin and /_local/seed-pages.
	BootstrapSecretHeader      = "X-Govig-Bootstrap-Secret"
	defaultBootstrapSecretFile = "env/dev/bootstrap_secret"
)

var (
	bootstrapSecretMu   sync.Mutex
	bootstrapSecret     string
	bootstrapSecretRead bool
)

// LocalBootstrapSecret returns BOOTSTRAP_SECRET when set (including empty, for tests),
// otherwise the trimmed contents of BOOTSTRAP_SECRET_FILE (default env/dev/bootstrap_secret).
func LocalBootstrapSecret() string {
	if v, ok := os.LookupEnv("BOOTSTRAP_SECRET"); ok {
		return strings.TrimSpace(v)
	}
	bootstrapSecretMu.Lock()
	defer bootstrapSecretMu.Unlock()
	if bootstrapSecretRead {
		return bootstrapSecret
	}
	bootstrapSecretRead = true
	path := strings.TrimSpace(os.Getenv("BOOTSTRAP_SECRET_FILE"))
	if path == "" {
		path = defaultBootstrapSecretFile
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	bootstrapSecret = strings.TrimSpace(string(b))
	return bootstrapSecret
}
