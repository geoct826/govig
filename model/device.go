package model

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"google.golang.org/appengine/v2/datastore"
)

const deviceKind = "Device"

// DeviceIDPattern is the hex form of RandomID (16 bytes).
var DeviceIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

type Device struct {
	UserId     string    `datastore:"UserId,noindex"`
	UserAgent  string    `datastore:"UserAgent,noindex"`
	CreatedAt  time.Time `datastore:"CreatedAt"`
	LastSeenAt time.Time `datastore:"LastSeenAt"`
}

func ValidDeviceID(id string) bool {
	return DeviceIDPattern.MatchString(id)
}

func DeviceGet(ctx context.Context, id string) (*Device, error) {
	if !ValidDeviceID(id) {
		return nil, datastore.ErrNoSuchEntity
	}
	var row Device
	if err := getByID(ctx, deviceKind, id, &row); err != nil {
		return nil, err
	}
	return &row, nil
}

func DeviceCreate(ctx context.Context, userAgent string) (string, error) {
	id, err := RandomID()
	if err != nil {
		return "", err
	}
	now := time.Now()
	row := &Device{
		UserAgent:  trimUA(userAgent),
		CreatedAt:  now,
		LastSeenAt: now,
	}
	if err := putByID(ctx, deviceKind, id, row); err != nil {
		return "", err
	}
	return id, nil
}

func DeviceTouch(ctx context.Context, id, userId, userAgent string) error {
	if !ValidDeviceID(id) {
		return errors.New("device id invalid")
	}
	var row Device
	err := getByID(ctx, deviceKind, id, &row)
	if err != nil {
		return err
	}
	row.LastSeenAt = time.Now()
	if userId != "" {
		row.UserId = userId
	}
	if ua := trimUA(userAgent); ua != "" {
		row.UserAgent = ua
	}
	return putByID(ctx, deviceKind, id, &row)
}

func trimUA(ua string) string {
	ua = strings.TrimSpace(ua)
	if len(ua) > 256 {
		return ua[:256]
	}
	return ua
}
