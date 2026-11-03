package model

import (
	"context"
	"errors"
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
func SetKnownScopeModels(names []string) {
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

	dbKind := "Scope"
	q := datastore.NewQuery(dbKind).Filter("UserId =", userId)

	var scopes []*Scope
	_, err := q.GetAll(ctx, &scopes)
	if err != nil {
		return nil, err
	}

	scopeList := []string{}
	for _, scope := range scopes {
		if PermCovers(scope.Permission, PermRead) {
			scopeList = append(scopeList, scope.Model+":"+helper.Itoa32(scope.Permission))
		}
	}
	_ = cache.PutUserScopes(ctx, userId, scopeList, cache.DefaultTTL)
	return scopeList, nil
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
