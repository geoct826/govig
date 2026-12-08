package account

import (
	"context"
	"errors"
	"time"

	"github.com/geoct826/govig/cache"
	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"

	"google.golang.org/appengine/v2/datastore"
)

const (
	EventDeviceMintLimited = "auth.device_mint_limited"
	EventDeviceUnknown     = "auth.device_unknown"
	msgDeviceMintLimited   = "Too many new devices from this network. Try again later."
	msgDeviceRequired      = "device registration required"
)

type deviceDetailResolver struct {
	id string
}

func (r *deviceDetailResolver) Id() string { return r.id }

type deviceMintLimitStatusResolver struct {
	defaultLimit       int32
	effectiveLimit     int32
	overrideActive     bool
	overrideTTLSeconds int32
}

func (r *deviceMintLimitStatusResolver) DefaultLimit() int32       { return r.defaultLimit }
func (r *deviceMintLimitStatusResolver) EffectiveLimit() int32     { return r.effectiveLimit }
func (r *deviceMintLimitStatusResolver) OverrideActive() bool      { return r.overrideActive }
func (r *deviceMintLimitStatusResolver) OverrideTTLSeconds() int32 { return r.overrideTTLSeconds }

func mintLimitStatus() *deviceMintLimitStatusResolver {
	return &deviceMintLimitStatusResolver{
		defaultLimit:       int32(store.DeviceMintIPLimit),
		effectiveLimit:     int32(store.DeviceMintIPLimit),
		overrideActive:     false,
		overrideTTLSeconds: int32(cache.DeviceMintOverrideTTL / time.Second),
	}
}

func (r *Resolver) DeviceRegister(ctx context.Context) (*deviceDetailResolver, error) {
	c := newContext(ctx, "Device Register")
	service.Logger(&c, "entered")

	existing := service.GetDeviceID(ctx)
	if model.ValidDeviceID(existing) {
		if _, err := model.DeviceGet(c.Ctx, existing); err == nil {
			return &deviceDetailResolver{id: existing}, nil
		} else if err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
			return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
		}
	}

	if err := allowDeviceMint(ctx, c); err != nil {
		return nil, err
	}
	id, err := model.DeviceCreate(c.Ctx, service.GetUserAgent(ctx))
	if err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.Event(&c, "INFO", "account.device_minted", "device minted")
	return &deviceDetailResolver{id: id}, nil
}

func allowDeviceMint(ctx context.Context, c service.ContextDetail) error {
	limit := store.DeviceMintIPLimit
	if overridden, ok, err := cache.GetDeviceMintLimitOverride(c.Ctx); err != nil {
		service.Event(&c, "ERROR", "app.error", err.Error())
	} else if ok {
		limit = overridden
	}
	allowed, err := model.RateHit(
		c.Ctx,
		store.DeviceMintIPAction,
		service.GetUserIP(ctx),
		limit,
		store.DeviceMintIPWindow,
	)
	if err != nil {
		return service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	if !allowed {
		return service.Fail(&c, "WARNING", EventDeviceMintLimited, msgDeviceMintLimited)
	}
	return nil
}

func (r *Resolver) DeviceMintLimitStatus(ctx context.Context) (*deviceMintLimitStatusResolver, error) {
	c := newContext(ctx, "Device Mint Limit Status")
	callerId := service.GetUserId(ctx)
	if err := require(c, callerId, "device", model.PermAdmin); err != nil {
		return nil, err
	}
	status := mintLimitStatus()
	if limit, ok, err := cache.GetDeviceMintLimitOverride(c.Ctx); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	} else if ok {
		status.effectiveLimit = int32(limit)
		status.overrideActive = true
	}
	return status, nil
}

func (r *Resolver) DeviceMintLimitOverrideSet(ctx context.Context, args struct {
	Limit int32
}) (*deviceMintLimitStatusResolver, error) {
	c := newContext(ctx, "Device Mint Limit Override Set")
	callerId := service.GetUserId(ctx)
	if err := require(c, callerId, "device", model.PermAdmin); err != nil {
		return nil, err
	}
	limit := int(args.Limit)
	if limit < 1 || limit > store.DeviceMintOverrideMax {
		return nil, service.Fail(&c, "WARNING", EventInputInvalid, "limit out of range")
	}
	if err := cache.SetDeviceMintLimitOverride(c.Ctx, limit); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.Event(&c, "INFO", "account.device_mint_override", "mint limit override set")
	return &deviceMintLimitStatusResolver{
		defaultLimit:       int32(store.DeviceMintIPLimit),
		effectiveLimit:     int32(limit),
		overrideActive:     true,
		overrideTTLSeconds: int32(cache.DeviceMintOverrideTTL / time.Second),
	}, nil
}

func (r *Resolver) DeviceMintLimitOverrideClear(ctx context.Context) (*deviceMintLimitStatusResolver, error) {
	c := newContext(ctx, "Device Mint Limit Override Clear")
	callerId := service.GetUserId(ctx)
	if err := require(c, callerId, "device", model.PermAdmin); err != nil {
		return nil, err
	}
	if err := cache.ClearDeviceMintLimitOverride(c.Ctx); err != nil {
		return nil, service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	service.Event(&c, "INFO", "account.device_mint_override", "mint limit override cleared")
	return mintLimitStatus(), nil
}

func requireDeviceID(ctx context.Context, c service.ContextDetail) (string, error) {
	id := service.GetDeviceID(ctx)
	if !model.ValidDeviceID(id) {
		return "", service.Fail(&c, "WARNING", EventInputInvalid, msgDeviceRequired)
	}
	if _, err := model.DeviceGet(c.Ctx, id); err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return "", service.Fail(&c, "WARNING", EventDeviceUnknown, msgDeviceRequired)
		}
		return "", service.Fail(&c, "ERROR", service.EventAppError, err.Error())
	}
	return id, nil
}
