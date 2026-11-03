package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGraphQLAuthRequiresUser(t *testing.T) {
	classify := func(field string) (RootAccess, bool) {
		switch field {
		case "health":
			return RootPublic, true
		case "persons":
			return RootUser, true
		default:
			return RootUser, false
		}
	}
	var hit bool
	h := GraphQLAuth(classify, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		w.WriteHeader(http.StatusOK)
	}))
	body := `{"query":"{ persons { items { email } } }"}`
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), authKey, "anonymous"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if hit {
		t.Fatal("handler ran")
	}
	var payload struct {
		Errors []struct {
			Message    string            `json:"message"`
			Extensions map[string]string `json:"extensions"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Errors) != 1 || payload.Errors[0].Message != "invalid token" {
		t.Fatalf("payload %+v", payload)
	}
	if payload.Errors[0].Extensions["code"] != EventAuthInvalid {
		t.Fatalf("code %+v", payload.Errors[0].Extensions)
	}
}

func TestGraphQLAuthAllowsPublicWithInvalidBearer(t *testing.T) {
	classify := func(field string) (RootAccess, bool) {
		return RootPublic, field == "health"
	}
	var hit bool
	h := GraphQLAuth(classify, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	body := `{"query":"{ health { status } }"}`
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), authKey, "invalid"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !hit {
		t.Fatal("handler skipped")
	}
}

func TestGraphQLAuthRefusesOptionalWithInvalidBearer(t *testing.T) {
	classify := func(field string) (RootAccess, bool) {
		return RootOptional, field == "person"
	}
	var hit bool
	h := GraphQLAuth(classify, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	body := `{"query":"{ person { email } }"}`
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), authKey, "invalid"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if hit {
		t.Fatal("handler ran")
	}
}

func TestGraphQLAuthAllowsUserWhenSignedIn(t *testing.T) {
	classify := func(field string) (RootAccess, bool) {
		return RootUser, true
	}
	var hit bool
	h := GraphQLAuth(classify, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	body := `{"query":"{ persons { items { email } } }"}`
	ctx := context.WithValue(context.Background(), authKey, "user")
	ctx = context.WithValue(ctx, UserIdKey, "u1")
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(body))
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !hit {
		t.Fatal("handler skipped")
	}
}
