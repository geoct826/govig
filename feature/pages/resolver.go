package pages

import (
	"context"
	"strings"

	_ "embed"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

type Resolver struct{}

//go:embed schema.graphql
var Schema string

func newContext(ctx context.Context, functionName string) service.ContextDetail {
	return service.ContextDetail{
		Ctx:          service.GetGAEContext(ctx),
		FunctionName: functionName,
		TranID:       service.GetTranID(ctx),
	}
}

func require(c service.ContextDetail, userId, scope string, need int32) error {
	if strings.TrimSpace(userId) == "" {
		return service.Fail(&c, "WARNING", service.EventAuthInvalid, "invalid token")
	}
	have, err := model.ScopeGetFromUserId(c.Ctx, scope, userId)
	if err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !model.PermCovers(have, need) {
		return service.Fail(&c, "WARNING", service.EventAuthForbidden, "action not allowed")
	}
	return nil
}

func kindToGraphQL(kind string) string {
	switch kind {
	case model.BlockMarkdown:
		return "MARKDOWN"
	case model.BlockList:
		return "LIST"
	case model.BlockSteps:
		return "STEPS"
	case model.BlockHero:
		return "HERO"
	case model.BlockCTA:
		return "CTA"
	default:
		return kind
	}
}

func kindFromGraphQL(kind string) string {
	switch strings.ToUpper(strings.TrimSpace(kind)) {
	case "MARKDOWN":
		return model.BlockMarkdown
	case "LIST":
		return model.BlockList
	case "STEPS":
		return model.BlockSteps
	case "HERO":
		return model.BlockHero
	case "CTA":
		return model.BlockCTA
	default:
		return strings.TrimSpace(strings.ToLower(kind))
	}
}

func pathForSlug(slug string) string {
	if slug == "home" {
		return "/"
	}
	return "/" + slug
}
