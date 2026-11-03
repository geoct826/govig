package graphql

import (
	"context"

	_ "embed"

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
