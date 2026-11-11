package model

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/geoct826/govig/cache"
	"github.com/geoct826/govig/helper"

	"google.golang.org/appengine/v2/datastore"
)

// Permission levels on Scope. Higher includes lower. GraphQL still stores the int.
// 0 is no access (soft remove). ScopeSave accepts only 0–PermAdmin.
const (
	PermNone  int32 = 0
	PermRead  int32 = 1
	PermWrite int32 = 2
	PermAdmin int32 = 3
)

func PermCovers(have, need int32) bool {
	return have >= need
}

func ValidScopePermission(permission int32) bool {
	return permission >= PermNone && permission <= PermAdmin
}

// ErrUnknownScopeModel means the model name is not in feature.ScopeModels.
var ErrUnknownScopeModel = errors.New("unknown scope model")

// ErrInvalidScopePermission means permission is outside 0–3.
var ErrInvalidScopePermission = errors.New("invalid scope permission")

var knownScopeModels map[string]bool

// SetKnownScopeModels installs the catalog from feature wiregen.
// A nil names clears the catalog (tests).
func SetKnownScopeModels(names []string) {
	if names == nil {
		knownScopeModels = nil
		return
	}
	known := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		if name != "" {
			known[name] = true
		}
	}
	knownScopeModels = known
}

func KnownScopeModel(name string) bool {
	if knownScopeModels == nil {
		return true
	}
	return knownScopeModels[strings.ToLower(strings.TrimSpace(name))]
}

func knownScopeNames() []string {
	names := make([]string, 0, len(knownScopeModels))
	for name := range knownScopeModels {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

type Scope struct {
	Id         string `datastore:"ID"`
	UserId     string `datastore:"UserId"`
	Model      string `datastore:"Model"`
	Permission int32  `datastore:"Permission"`
}

func ScopeSave(ctx context.Context, userId, model string, permission int32) error {
	model = strings.ToLower(strings.TrimSpace(model))
	if !KnownScopeModel(model) {
		return ErrUnknownScopeModel
	}
	if !ValidScopePermission(permission) {
		return ErrInvalidScopePermission
	}
	dbKind := "Scope"

	scopeItem := &Scope{
		Id:         helper.FNVHash(userId + "-" + model),
		UserId:     userId,
		Model:      model,
		Permission: permission,
	}

	if err := putByID(ctx, dbKind, scopeItem.Id, scopeItem); err != nil {
		return err
	}
	return cache.ForgetUserScopes(ctx, userId)
}

func ScopesGetFromUserId(ctx context.Context, userId string) ([]string, error) {
	if userId == "" {
		return nil, nil
	}
	if cached, ok, err := cache.UserScopes(ctx, userId); err == nil && ok {
		return cached, nil
	}

	scopes, err := scopesForUser(ctx, userId)
	if err != nil {
		return nil, err
	}

	scopeList := []string{}
	for _, scope := range scopes {
		if scope != nil && PermCovers(scope.Permission, PermRead) {
			scopeList = append(scopeList, scope.Model+":"+helper.Itoa32(scope.Permission))
		}
	}
	_ = cache.PutUserScopes(ctx, userId, scopeList, cache.DefaultTTL)
	return scopeList, nil
}

// Key gets: a UserId query on dev_appserver misses a write for >=100ms, and that miss was cached.
func scopesForUser(ctx context.Context, userId string) ([]*Scope, error) {
	if knownScopeModels == nil {
		// shortcut: query while the catalog is unset; drop when every caller sets it
		q := datastore.NewQuery("Scope").Filter("UserId =", userId)
		var scopes []*Scope
		_, err := q.GetAll(ctx, &scopes)
		return scopes, err
	}
	names := knownScopeNames()
	if len(names) == 0 {
		return nil, nil
	}
	keys := make([]*datastore.Key, len(names))
	rows := make([]*Scope, len(names))
	for i, name := range names {
		keys[i] = keyByID(ctx, "Scope", helper.FNVHash(userId+"-"+name))
	}
	if err := missingEntities(datastore.GetMulti(ctx, keys, rows)); err != nil {
		return nil, err
	}
	return rows, nil
}

func ScopeGetFromUserId(ctx context.Context, model, userId string) (int32, error) {
	model = strings.ToLower(model)
	scopes, err := ScopesGetFromUserId(ctx, userId)
	if err != nil {
		return 0, err
	}
	for _, scope := range scopes {
		name, rest, ok := strings.Cut(scope, ":")
		if ok && name == model {
			return helper.Atoi32(rest), nil
		}
	}
	return 0, nil
}
