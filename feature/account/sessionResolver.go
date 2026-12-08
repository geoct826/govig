package account

import (
	"context"
	"time"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

func (r *Resolver) Session(ctx context.Context) *sessionDetailResolver {
	c := newContext(ctx, "Session")
	userId := service.GetUserId(ctx)

	service.Logger(&c, "entered")

	return &sessionDetailResolver{
		c:            c,
		userId:       userId,
		accessToken:  "",
		refreshToken: "",
	}
}

func (r *Resolver) Sessions(ctx context.Context) []*userSessionDetailResolver {
	c := newContext(ctx, "Sessions")
	userId := service.GetUserId(ctx)
	service.Logger(&c, "entered")
	if userId == "" {
		return []*userSessionDetailResolver{}
	}
	rows, err := model.SessionsByUserId(c.Ctx, userId)
	if err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
		return nil
	}
	current := service.GetAccessSessionID(ctx)
	out := make([]*userSessionDetailResolver, 0, len(rows))
	for _, row := range rows {
		out = append(out, &userSessionDetailResolver{
			id:        row.Id,
			deviceId:  row.DeviceId,
			userAgent: row.UserAgent,
			createdAt: row.GeneratedTime.UTC().Format(time.RFC3339),
			expiresAt: row.ExpiresAt.UTC().Format(time.RFC3339),
			current:   row.Id == current,
		})
	}
	return out
}

type userSessionDetailResolver struct {
	id        string
	deviceId  string
	userAgent string
	createdAt string
	expiresAt string
	current   bool
}

func (r *userSessionDetailResolver) Id() string        { return r.id }
func (r *userSessionDetailResolver) DeviceId() string  { return r.deviceId }
func (r *userSessionDetailResolver) UserAgent() string { return r.userAgent }
func (r *userSessionDetailResolver) CreatedAt() string { return r.createdAt }
func (r *userSessionDetailResolver) ExpiresAt() string { return r.expiresAt }
func (r *userSessionDetailResolver) Current() bool     { return r.current }

type sessionDetailResolver struct {
	c            service.ContextDetail
	userId       string
	accessToken  string
	refreshToken string
}

func (r *sessionDetailResolver) UserId() string {
	return r.userId
}

func (r *sessionDetailResolver) AccessToken() string {
	return r.accessToken
}

func (r *sessionDetailResolver) RefreshToken() string {
	return r.refreshToken
}

func (r *sessionDetailResolver) Scopes() []*scopeDetailResolver {

	service.Logger(&r.c, "scope entered")

	scopes, err := model.ScopesGetFromUserId(r.c.Ctx, r.userId)
	if err != nil {
		service.Event(&r.c, "ERROR", "app.error", err.Error())
		return nil
	}
	return scopeDetails(scopes)
}
