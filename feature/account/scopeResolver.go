package account

import (
	"strings"

	"github.com/geoct826/govig/helper"
)

func scopeDetails(scopes []string) []*scopeDetailResolver {
	resolvers := make([]*scopeDetailResolver, 0, len(scopes))
	for _, scope := range scopes {
		modelName, rest, ok := strings.Cut(scope, ":")
		if !ok {
			continue
		}
		permission, _, _ := strings.Cut(rest, ":")
		resolvers = append(resolvers, &scopeDetailResolver{
			model:      modelName,
			permission: helper.Atoi32(permission),
		})
	}
	return resolvers
}

type scopeDetailResolver struct {
	userId     string
	model      string
	permission int32
}

func (r *scopeDetailResolver) UserId() string {
	return r.userId
}

func (r *scopeDetailResolver) Model() string {
	return r.model
}

func (r *scopeDetailResolver) Permission() int32 {
	return r.permission
}
