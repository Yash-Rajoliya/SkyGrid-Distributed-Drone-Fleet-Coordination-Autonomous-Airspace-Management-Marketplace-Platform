package authentication

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrUnauthenticated = errors.New("telemetry device or token unauthenticated")
	ErrExpiredToken    = errors.New("telemetry credentials expired")
)

type Credentials struct {
	TenantID  string
	DeviceID  string
	Token     string
	ExpiresAt time.Time
}

type TokenVerifier interface {
	Verify(ctx context.Context, tenantID, deviceID, token string, now time.Time) (bool, time.Time, error)
}

type Authenticator struct {
	verifier TokenVerifier
	now      func() time.Time
}

func New(verifier TokenVerifier) *Authenticator {
	return &Authenticator{
		verifier: verifier,
		now:      time.Now,
	}
}

func (a *Authenticator) Authenticate(ctx context.Context, cred Credentials) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if a == nil || a.verifier == nil {
		return errors.New("token verifier is required")
	}

	tenantID := strings.TrimSpace(cred.TenantID)
	deviceID := strings.TrimSpace(cred.DeviceID)
	token := strings.TrimSpace(cred.Token)

	if tenantID == "" || deviceID == "" || token == "" {
		return ErrUnauthenticated
	}

	nowFn := a.now
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn().UTC()

	if !cred.ExpiresAt.IsZero() && !now.Before(cred.ExpiresAt) {
		return ErrExpiredToken
	}

	valid, expiresAt, err := a.verifier.Verify(ctx, tenantID, deviceID, token, now)
	if err != nil {
		return err
	}
	if !valid {
		return ErrUnauthenticated
	}
	if !expiresAt.IsZero() && !now.Before(expiresAt) {
		return ErrExpiredToken
	}

	return nil
}