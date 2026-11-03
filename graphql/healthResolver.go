package graphql

import (
	"context"
	"time"

	"github.com/geoct826/govig/service"
)

func (r *Resolver) Health(ctx context.Context) *healthDetailResolver {
	c := newContext(ctx, "Health")

	service.Logger(&c, "entered")

	return &healthDetailResolver{
		status: "ok",
		time:   time.Now().Format(time.RFC3339),
	}
}

type healthDetailResolver struct {
	status string
	time   string
}

func (r *healthDetailResolver) Status() string {
	return r.status
}

func (r *healthDetailResolver) Time() string {
	return r.time
}
