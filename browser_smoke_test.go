//go:build browser_smoke

package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/geoct826/govig/feature/account"
	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/feature/pages"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
	"google.golang.org/appengine/v2"
)

func TestMain(m *testing.M) { os.Exit(dstest.Main(m)) }

func TestBrowserSmoke(t *testing.T) {
	ctx := dstest.Context(t)
	mux := http.NewServeMux()
	mountApp(mux)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r.WithContext(appengine.WithContext(r.Context(), r.WithContext(ctx))))
	}))
	defer api.Close()
	t.Setenv("PUBLIC_BASE_URL", api.URL)
	t.Setenv("TASK_QUEUE_SECRET", "")
	sendMail := helper.EmailSender
	helper.EmailSender = func(string, string, string, string) error {
		return errors.New("external mail disabled in browser smoke tests")
	}
	t.Cleanup(func() { helper.EmailSender = sendMail })
	initSmokeKeys(t)

	admin, err := account.BootstrapAdmin(ctx, "ci-admin@example.test", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.ScopeSave(ctx, admin.UserId, "page", model.PermWrite); err != nil {
		t.Fatal(err)
	}
	reader := &model.Person{
		Id: "ci-reader", Email: "ci-reader@example.test", FirstName: "Smoke", LastName: "Reader",
		Validated: true, CreatedTime: time.Now().Format(time.RFC3339),
	}
	if err := model.PersonSave(ctx, reader); err != nil {
		t.Fatal(err)
	}
	// The browser verifies a real stored OTP; the mail worker has its own tests.
	code, _, err := store.MintOTP(ctx, reader.Id, "")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := pages.SeedPages(ctx); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []model.SitePage{
		{Slug: "seo-unlisted", Title: "Unlisted public page", Published: true},
		{Slug: "seo-draft", Title: "Private draft"},
	} {
		if err := model.SitePageSave(ctx, &fixture); err != nil {
			t.Fatal(err)
		}
	}
	dist := filepath.Join(t.TempDir(), "expo")
	export := exec.CommandContext(t.Context(), "npm", "run", "build:web", "--", "--max-workers", "2", "--output-dir", dist)
	export.Dir = "apps/mobile"
	export.Env = append(os.Environ(), "EXPO_PUBLIC_API_URL="+api.URL+"/graphql", "EXPO_PUBLIC_SITE_URL=https://product.example.test", "GOVIG_WEB_INDEX=1", "EXPO_PUBLIC_GA_MEASUREMENT_ID=G-TEST", "EXPO_NO_DOTENV=1", "EXPO_NO_CLIENT_ENV_VARS=0", "EXPO_OFFLINE=1", "CI=1")
	runSmokeCommand(t, export)

	t.Run("SEO", func(t *testing.T) {
		check := func(file string, fragments ...string) {
			t.Helper()
			content, err := os.ReadFile(filepath.Join(dist, file))
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range fragments {
				if !strings.Contains(string(content), fragment) {
					t.Errorf("%s missing %q", file, fragment)
				}
			}
		}
		check("index.html", "What you can build", "https://product.example.test/", "og:image", "application/ld+json", `href="/get-started"`)
		check("get-started.html", "<title>Get started | Govig</title>", ">Install the toolchain</h2>", "https://product.example.test/get-started", `name="description"`, `name="twitter:card"`)
		check("account/sign-in.html", "noindex")
		check("app/account.html", "noindex")
		check("404.html", "Page not found", "noindex")
		check("robots.txt", "Sitemap: https://product.example.test/sitemap.xml")
		check("sitemap.xml", "<loc>https://product.example.test/seo-unlisted</loc>")
		sitemap, err := os.ReadFile(filepath.Join(dist, "sitemap.xml"))
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{"/seo-draft", "/account/sign-in", "/app/account"} {
			if strings.Contains(string(sitemap), private) {
				t.Errorf("unexpected sitemap entry %s", private)
			}
		}
		if _, err := os.Stat(filepath.Join(dist, "seo-draft.html")); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("draft HTML must be absent, got %v", err)
		}
	})

	t.Run("Browser", func(t *testing.T) {
		if _, err := os.Stat("dist/app/index.html"); err != nil {
			t.Fatal("build the admin first with npm run build: ", err)
		}
		files := http.FileServer(http.Dir(dist))
		expo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
			if name != "" {
				if _, err := fs.Stat(os.DirFS(dist), name); errors.Is(err, fs.ErrNotExist) {
					if _, err := fs.Stat(os.DirFS(dist), name+".html"); err == nil {
						http.ServeFile(w, r, filepath.Join(dist, name+".html"))
						return
					}
					body, err := os.ReadFile(filepath.Join(dist, "404.html"))
					if err != nil {
						http.NotFound(w, r)
						return
					}
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write(body)
					return
				}
			}
			files.ServeHTTP(w, r)
		}))
		defer expo.Close()
		t.Setenv("CORS_ORIGINS", expo.URL)

		browser := exec.CommandContext(t.Context(), "node", "node_modules/@playwright/test/cli.js",
			"test", "dev/smoke.spec.mjs", "--workers=1", "--reporter=line", "--output", filepath.Join(t.TempDir(), "playwright"))
		browser.Env = append(os.Environ(),
			"SMOKE_ADMIN_URL="+api.URL, "SMOKE_EXPO_URL="+expo.URL,
			"SMOKE_ADMIN_EMAIL="+admin.Email, "SMOKE_ADMIN_PASSWORD="+admin.Password,
			"SMOKE_READER_EMAIL="+reader.Email, "SMOKE_READER_CODE="+code,
		)
		runSmokeCommand(t, browser)
	})
}

func runSmokeCommand(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s: %v", cmd.Path, err)
	}
}

func initSmokeKeys(t *testing.T) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	privatePath := filepath.Join(dir, "private.pem")
	publicPath := filepath.Join(dir, "public.pem")
	publicKey, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	for file, block := range map[string]*pem.Block{
		privatePath: {Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)},
		publicPath:  {Type: "PUBLIC KEY", Bytes: publicKey},
	} {
		if err := os.WriteFile(file, pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("JWT_PRIVATE_KEY_PATH", privatePath)
	t.Setenv("JWT_PUBLIC_KEY_PATH", publicPath)
	if err := service.InitJWTKeys(); err != nil {
		t.Fatal(err)
	}
}
