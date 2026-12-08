package account

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
)

func TestBootstrapAdminCreatesAndElevates(t *testing.T) {
	ctx := dstest.Context(t)
	email := "admin-" + t.Name() + "@example.com"

	first, err := BootstrapAdmin(ctx, email, false)
	if err != nil {
		t.Fatal(err)
	}
	if first.Password == "" || first.UserId == "" || first.PersonId == "" {
		t.Fatalf("first: %+v", first)
	}
	ok, err := store.ShibbolethCheck(ctx, first.UserId, first.Password)
	if err != nil || !ok {
		t.Fatalf("password check: %v %v", ok, err)
	}
	scopes, err := model.ScopesGetFromUserId(ctx, first.UserId)
	if err != nil {
		t.Fatal(err)
	}
	wantPerson := fmt.Sprintf("person:%d", model.PermAdmin)
	wantScope := fmt.Sprintf("scope:%d", model.PermAdmin)
	wantDevice := fmt.Sprintf("device:%d", model.PermAdmin)
	wantJob := fmt.Sprintf("job:%d", model.PermAdmin)
	if !contains(scopes, wantPerson) || !contains(scopes, wantScope) || !contains(scopes, wantDevice) || !contains(scopes, wantJob) {
		t.Fatalf("scopes: %v", scopes)
	}

	second, err := BootstrapAdmin(ctx, email, false)
	if err != nil {
		t.Fatal(err)
	}
	if second.Password != "" {
		t.Fatalf("re-run reset password: %+v", second)
	}
	if second.UserId != first.UserId {
		t.Fatalf("userId changed: %q → %q", first.UserId, second.UserId)
	}
	ok, err = store.ShibbolethCheck(ctx, first.UserId, first.Password)
	if err != nil || !ok {
		t.Fatalf("password should be unchanged: %v %v", ok, err)
	}

	third, err := BootstrapAdmin(ctx, email, true)
	if err != nil {
		t.Fatal(err)
	}
	if third.Password == "" || third.Password == first.Password {
		t.Fatalf("password-reset: %+v", third)
	}
	ok, err = store.ShibbolethCheck(ctx, first.UserId, first.Password)
	if err != nil || ok {
		t.Fatalf("old password should fail: %v %v", ok, err)
	}
	ok, err = store.ShibbolethCheck(ctx, third.UserId, third.Password)
	if err != nil || !ok {
		t.Fatalf("new password check: %v %v", ok, err)
	}
}

func TestBootstrapAdminHTTPSecret(t *testing.T) {
	t.Setenv("BOOTSTRAP_SECRET", "test-bootstrap-secret")

	req := httptest.NewRequest(http.MethodPost, bootstrapPath, strings.NewReader(`{"email":"bad"}`))
	rec := httptest.NewRecorder()
	bootstrapAdminHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("no secret: %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, bootstrapPath, strings.NewReader(`{"email":"x@example.com"}`))
	req.Header.Set(bootstrapSecretHeader, "test-bootstrap-secret")
	req = req.WithContext(dstest.Context(t))
	rec = httptest.NewRecorder()
	bootstrapAdminHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got BootstrapResult
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Email != "x@example.com" || got.Password == "" {
		t.Fatalf("got %+v", got)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
