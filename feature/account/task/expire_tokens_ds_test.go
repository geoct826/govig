package task

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"google.golang.org/appengine/v2/datastore"

	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
)

func TestMain(m *testing.M) {
	os.Exit(dstest.Main(m))
}

func TestExpireTokensDeletesExpiredSession(t *testing.T) {
	ctx := dstest.Context(t)
	key := datastore.NewKey(ctx, "Session", "expired-session", 0, nil)
	row := &model.Session{
		Token:         "x",
		UserId:        "u1",
		GeneratedTime: time.Now().Add(-2 * time.Hour),
		ExpiresAt:     time.Now().Add(-time.Minute),
		UpdatedTime:   time.Now().Add(-time.Hour),
	}
	if _, err := datastore.Put(ctx, key, row); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, ExpireTokensPath, nil).WithContext(ctx)
	req.Header.Set("X-Appengine-Cron", "true")
	rec := httptest.NewRecorder()
	ExpireTokens(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}

	var got model.Session
	err := datastore.Get(ctx, key, &got)
	if !errors.Is(err, datastore.ErrNoSuchEntity) {
		t.Fatalf("expired session: %v", err)
	}
}
