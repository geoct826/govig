package jobs

import (
	"context"
	_ "embed"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
	"github.com/graph-gophers/graphql-go"
	"google.golang.org/appengine/v2/datastore"
)

//go:embed schema.graphql
var Schema string

var Scopes = []string{"job"}

type Resolver struct{}

func Mount(*http.ServeMux) {}

func require(ctx context.Context, action string, need int32) (service.ContextDetail, error) {
	c := service.ContextDetail{Ctx: service.GetGAEContext(ctx), FunctionName: action, TranID: service.GetTranID(ctx)}
	userID := service.GetUserId(ctx)
	if userID == "" {
		return c, service.Fail(&c, "WARNING", service.EventAuthInvalid, "invalid token")
	}
	have, err := model.ScopeGetFromUserId(c.Ctx, "job", userID)
	if err != nil {
		return c, service.Fail(&c, "ERROR", service.EventAppError, "Could not check job permissions.")
	}
	if !model.PermCovers(have, need) {
		return c, service.Fail(&c, "WARNING", service.EventAuthForbidden, "action not allowed")
	}
	return c, nil
}

func (*Resolver) Jobs(ctx context.Context, args struct {
	Limit  *int32
	Cursor *string
}) (*pageResolver, error) {
	c, err := require(ctx, "Jobs", model.PermRead)
	if err != nil {
		return nil, err
	}
	limit, cursor := 0, ""
	if args.Limit != nil {
		limit = int(*args.Limit)
	}
	if args.Cursor != nil {
		cursor = *args.Cursor
	}
	rows, next, err := model.JobsPage(c.Ctx, limit, cursor)
	if errors.Is(err, model.ErrInvalidCursor) {
		return nil, service.Fail(&c, "WARNING", "app.invalid", "invalid cursor")
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, "Could not load jobs.")
	}
	items := make([]*jobResolver, len(rows))
	for i, j := range rows {
		items[i] = &jobResolver{job: j}
	}
	return &pageResolver{items, next}, nil
}

func (*Resolver) JobRetry(ctx context.Context, args struct{ ID graphql.ID }) (*jobResolver, error) {
	c, err := require(ctx, "Retry Job", model.PermAdmin)
	if err != nil {
		return nil, err
	}
	id := string(args.ID)
	if len(id) != 64 {
		return nil, service.Fail(&c, "WARNING", "app.invalid", "invalid job id")
	}
	job, err := model.JobGet(c.Ctx, id)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil, service.Fail(&c, "WARNING", "app.invalid", "job not found")
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, "Could not load the job.")
	}
	retry, err := service.RetryJob(ctx, job, service.GetUserId(ctx))
	if errors.Is(err, model.ErrJobNotRetryable) {
		return nil, service.Fail(&c, "WARNING", "job.not_retryable", err.Error())
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, "Could not queue the retry.")
	}
	return &jobResolver{job: retry}, nil
}

type pageResolver struct {
	items      []*jobResolver
	nextCursor string
}

func (r *pageResolver) Items() []*jobResolver { return r.items }
func (r *pageResolver) NextCursor() string    { return r.nextCursor }

type jobResolver struct {
	job *model.Job
}

func (r *jobResolver) ID() graphql.ID        { return graphql.ID(r.job.ID) }
func (r *jobResolver) Kind() string          { return strings.TrimPrefix(r.job.Path, "/tasks/") }
func (r *jobResolver) Queue() string         { return r.job.Queue }
func (r *jobResolver) Status() string        { return r.job.Status }
func (r *jobResolver) Outcome() string       { return r.job.Outcome }
func (r *jobResolver) CreatedAt() string     { return r.job.CreatedAt.UTC().Format(time.RFC3339) }
func (r *jobResolver) UpdatedAt() string     { return r.job.UpdatedAt.UTC().Format(time.RFC3339) }
func (r *jobResolver) CanRetry() bool        { return service.JobCanRetry(r.job) }
func (r *jobResolver) ParentId() *graphql.ID { return optionalID(r.job.ParentID) }
func (r *jobResolver) RetryId() *graphql.ID  { return optionalID(r.job.RetryID) }
func (r *jobResolver) RequestedBy() *string {
	if r.job.RequestedBy == "" {
		return nil
	}
	return &r.job.RequestedBy
}

func (r *jobResolver) Label() *string {
	if r.job.Label == "" {
		return nil
	}
	return &r.job.Label
}

func optionalID(value string) *graphql.ID {
	if value == "" {
		return nil
	}
	id := graphql.ID(value)
	return &id
}

func (r *jobResolver) Attempts() ([]*attemptResolver, error) {
	attempts, err := r.job.Attempts()
	if err != nil {
		return nil, errors.New("Could not load job attempts.")
	}
	rows := make([]*attemptResolver, len(attempts))
	for i, attempt := range attempts {
		rows[i] = &attemptResolver{attempt}
	}
	return rows, nil
}

type attemptResolver struct{ attempt model.JobAttempt }

func (r *attemptResolver) Retry() int32      { return r.attempt.Retry }
func (r *attemptResolver) Outcome() string   { return r.attempt.Outcome }
func (r *attemptResolver) StartedAt() string { return r.attempt.StartedAt.UTC().Format(time.RFC3339) }
func (r *attemptResolver) FinishedAt() *string {
	if r.attempt.FinishedAt.IsZero() {
		return nil
	}
	value := r.attempt.FinishedAt.UTC().Format(time.RFC3339)
	return &value
}
