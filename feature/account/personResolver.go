package account

import (
	"context"
	"errors"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

func (r *Resolver) Person(ctx context.Context) (*personDetailResolver, error) {
	c := newContext(ctx, "User")
	userId := service.GetUserId(ctx)

	service.Logger(&c, "entered")

	if userId == "" {
		return nil, nil
	}

	service.Logger(&c, "user id: "+userId)

	personId, err := model.UserGetPersonIdFromUserId(c.Ctx, userId)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}

	person, err := model.PersonGet(c.Ctx, personId)

	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}

	return newPersonDetail(c, userId, userId, personId, person), nil
}

func (r *Resolver) Persons(ctx context.Context, args struct {
	Limit  *int32
	Cursor *string
}) (*personPageResolver, error) {
	c := newContext(ctx, "Persons")
	currentUserId := service.GetUserId(ctx)

	service.Logger(&c, "entered")

	if err := require(c, currentUserId, "person", model.PermRead); err != nil {
		return nil, err
	}

	limit := 0
	if args.Limit != nil {
		limit = int(*args.Limit)
	}
	cursor := ""
	if args.Cursor != nil {
		cursor = *args.Cursor
	}

	persons, next, err := model.PersonsPage(c.Ctx, limit, cursor)
	if errors.Is(err, model.ErrInvalidCursor) {
		return nil, service.Fail(&c, "WARNING", "app.invalid", err.Error())
	}
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}

	personIds := make([]string, len(persons))
	for i, person := range persons {
		personIds[i] = person.Id
	}
	userIds, err := model.UsersByPersonId(c.Ctx, personIds)
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}

	resolvers := make([]*personDetailResolver, len(persons))
	for i, person := range persons {
		resolvers[i] = newPersonDetail(c, currentUserId, userIds[i], person.Id, person)
	}

	return &personPageResolver{items: resolvers, nextCursor: next}, nil
}

type personPageResolver struct {
	items      []*personDetailResolver
	nextCursor string
}

func (r *personPageResolver) Items() []*personDetailResolver {
	return r.items
}

func (r *personPageResolver) NextCursor() string {
	return r.nextCursor
}

type personDetailResolver struct {
	c             service.ContextDetail
	currentUserId string
	userId        string
	personId      string
	email         string
	firstName     string
	lastName      string
	validated     bool
	sessionCount  int
	scopes        []*scopeDetailResolver
}

func (r *personDetailResolver) Email() string {
	return r.email
}

func (r *personDetailResolver) FirstName() string {
	return r.firstName
}

func (r *personDetailResolver) LastName() string {
	return r.lastName
}

func (r *personDetailResolver) Validated() bool {
	return r.validated
}

func newPersonDetail(c service.ContextDetail, currentUserId, userId, personId string, person *model.Person) *personDetailResolver {
	return &personDetailResolver{
		c:             c,
		currentUserId: currentUserId,
		userId:        userId,
		personId:      personId,
		email:         person.Email,
		firstName:     person.FirstName,
		lastName:      person.LastName,
		validated:     person.Validated,
	}
}

func (r *personDetailResolver) UserId() *string {
	if r.userId == "" {
		return nil
	}
	return &r.userId
}

func (r *personDetailResolver) SessionCount() int32 {
	if !allowsSelfOr(r.c, r.currentUserId, r.userId, "session", model.PermRead) {
		service.Event(&r.c, "WARNING", "auth.forbidden", "session count not allowed")
		return 0
	}

	sessionCount, err := model.SessionCountByUserId(r.c.Ctx, r.userId)
	if err != nil {
		service.Event(&r.c, "ERROR", "app.error", err.Error())
		return 0
	}
	return int32(sessionCount)
}

func (r *personDetailResolver) Scopes() []*scopeDetailResolver {
	if !allowsSelfOr(r.c, r.currentUserId, r.userId, "scope", model.PermRead) {
		service.Event(&r.c, "WARNING", "auth.forbidden", "scopes not allowed")
		return nil
	}
	scopes, err := model.ScopesGetFromUserId(r.c.Ctx, r.userId)
	if err != nil {
		service.Event(&r.c, "ERROR", "app.error", err.Error())
		return nil
	}
	return scopeDetails(scopes)
}
