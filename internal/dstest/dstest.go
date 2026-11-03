// Package dstest gives tests an App Engine Datastore context.
// In-memory tests stay on context.Background. Call Context when the code Puts.
package dstest

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/appengine/v2"
	"google.golang.org/appengine/v2/aetest"
)

var (
	startOnce sync.Once
	inst      aetest.Instance
	startErr  error
)

// Main runs tests then kills the API server. Packages that call Context need:
//
//	func TestMain(m *testing.M) { os.Exit(dstest.Main(m)) }
func Main(m *testing.M) int {
	code := m.Run()
	if inst != nil {
		inst.Close()
		inst = nil
	}
	return code
}

// Context is an App Engine request context with its own Datastore namespace.
func Context(t *testing.T) context.Context {
	t.Helper()
	startOnce.Do(start)
	if startErr != nil {
		t.Fatalf("dstest: App Engine APIs: %v\ninstall the Cloud SDK and put dev_appserver.py on PATH (see README)", startErr)
	}
	req, err := inst.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := appengine.Namespace(appengine.NewContext(req), namespace(t))
	if err != nil {
		t.Fatal(err)
	}
	return ctx
}

func start() {
	prepareEnv()
	inst, startErr = aetest.NewInstance(&aetest.Options{
		StronglyConsistentDatastore: true,
		SuppressDevAppServerLog:     true,
		StartupTimeout:              60 * time.Second,
	})
}

func namespace(t *testing.T) string {
	s := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			return r
		default:
			return '_'
		}
	}, t.Name())
	if len(s) > 100 {
		return s[:100]
	}
	return s
}

func prepareEnv() {
	if os.Getenv("APPENGINE_DEV_APPSERVER") == "" {
		if path, err := lookDevAppserver(); err == nil {
			os.Setenv("APPENGINE_DEV_APPSERVER", path)
		}
	}
	root, err := findRoot()
	if err != nil {
		return
	}
	dir := filepath.Join(root, "dev", "python")
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return
	}
	merged := dir
	if cur := os.Getenv("PYTHONPATH"); cur != "" {
		merged = dir + string(os.PathListSeparator) + cur
	}
	os.Setenv("PYTHONPATH", merged)
}

func lookDevAppserver() (string, error) {
	if path := os.Getenv("GOVIG_DEV_APPSERVER"); path != "" {
		if isFile(path) {
			return path, nil
		}
	}
	if path, err := exec.LookPath("dev_appserver.py"); err == nil {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(home, "google-cloud-sdk", "bin", "dev_appserver.py")
	if isFile(path) {
		return path, nil
	}
	return "", errors.New("dev_appserver.py not found")
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if isFile(filepath.Join(dir, "app.yaml")) && isFile(filepath.Join(dir, "package.json")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("project not found")
		}
		dir = parent
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
