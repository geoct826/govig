package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/geoct826/govig/service"
)

const localAPIDefault = "http://localhost:8080"

// readLocalBootstrapSecret loads BOOTSTRAP_SECRET or the file under root (CLI local POSTs).
func readLocalBootstrapSecret(root string) (string, error) {
	if secret := strings.TrimSpace(os.Getenv("BOOTSTRAP_SECRET")); secret != "" {
		return secret, nil
	}
	secretPath := strings.TrimSpace(os.Getenv("BOOTSTRAP_SECRET_FILE"))
	if secretPath == "" {
		secretPath = filepath.Join(root, "env/dev/bootstrap_secret")
	} else if !filepath.IsAbs(secretPath) {
		secretPath = filepath.Join(root, secretPath)
	}
	b, err := os.ReadFile(secretPath)
	if err != nil {
		return "", fmt.Errorf("read bootstrap secret: %w (is govig dev running?)", err)
	}
	secret := strings.TrimSpace(string(b))
	if secret == "" {
		return "", fmt.Errorf("bootstrap secret is empty")
	}
	return secret, nil
}

// postLocalBootstrap POSTs body to a /_local/… path with the bootstrap secret header.
func postLocalBootstrap(root, path string, body []byte) (status int, raw []byte, err error) {
	secret, err := readLocalBootstrapSecret(root)
	if err != nil {
		return 0, nil, err
	}
	base := strings.TrimSpace(os.Getenv("GOVIG_API_URL"))
	if base == "" {
		base = localAPIDefault
	}
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(service.BootstrapSecretHeader, secret)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("POST %s (is govig dev running?): %w", base, err)
	}
	defer res.Body.Close()
	raw, _ = io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, raw, nil
}
