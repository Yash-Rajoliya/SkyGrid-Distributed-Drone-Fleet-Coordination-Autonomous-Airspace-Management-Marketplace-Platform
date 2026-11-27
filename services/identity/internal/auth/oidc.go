package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

var (
	ErrInvalidToken    = errors.New("invalid oidc token")
	ErrInvalidAudience = errors.New("invalid token audience")
	ErrInvalidIssuer   = errors.New("invalid token issuer")
	ErrMissingSubject  = errors.New("missing token subject")
	ErrExpiredOIDCToken = errors.New("oidc token expired")
)

const maxAuthenticationAge = 24 * time.Hour

type OIDCProvider struct {
	issuer   string
	audience string
	provider *oidc.Provider
	ready    atomic.Bool
}

func NewOIDCProvider(
	ctx context.Context,
	issuer string,
	audience string,
) (*OIDCProvider, error) {
	issuer = strings.TrimRight(strings.TrimSpace(issuer), "/")
	audience = strings.TrimSpace(audience)

	if issuer == "" {
		return nil, errors.New("oidc issuer is required")
	}

	if audience == "" {
		return nil, errors.New("oidc audience is required")
	}

	if ctx == nil {
		return nil, errors.New("context must not be nil")
	}

	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discover oidc provider: %w", err)
	}

	result := &OIDCProvider{
		issuer:   issuer,
		audience: audience,
		provider: provider,
	}

	result.ready.Store(true)

	return result, nil
}

func (p *OIDCProvider) Ready() bool {
	return p != nil && p.ready.Load()
}

type Claims struct {
	Subject           string   `json:"sub"`
	Email             string   `json:"email"`
	Name              string   `json:"name"`
	TenantID          string   `json:"tenant_id"`
	Roles             []string `json:"roles"`
	Scopes            []string `json:"scope"`
	AuthenticationTime int64    `json:"auth_time"`
}

type OIDCValidator struct {
	provider *OIDCProvider
	verifier *oidc.IDTokenVerifier
}

func NewOIDCValidator(provider *OIDCProvider) *OIDCValidator {
	if provider == nil || provider.provider == nil {
		return &OIDCValidator{}
	}

	return &OIDCValidator{
		provider: provider,
		verifier: provider.provider.Verifier(
			&oidc.Config{
				ClientID: provider.audience,
			},
		),
	}
}

func (v *OIDCValidator) Ready() bool {
	return v != nil &&
		v.provider != nil &&
		v.provider.Ready() &&
		v.verifier != nil
}

func (v *OIDCValidator) Validate(
	ctx context.Context,
	rawToken string,
) (*Claims, error) {
	if !v.Ready() {
		return nil, errors.New("oidc validator is not ready")
	}

	if ctx == nil {
		return nil, errors.New("context must not be nil")
	}

	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil, ErrInvalidToken
	}

	idToken, err := v.verifier.Verify(ctx, rawToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	now := timeNow()
	if idToken.Expiry.IsZero() || !idToken.Expiry.After(now) {
		return nil, ErrExpiredOIDCToken
	}

	tokenIssuer := strings.TrimRight(strings.TrimSpace(idToken.Issuer), "/")
	if tokenIssuer == "" || tokenIssuer != v.provider.issuer {
		return nil, ErrInvalidIssuer
	}

	if len(idToken.Audience) == 0 || !hasAudience(idToken.Audience, v.provider.audience) {
		return nil, ErrInvalidAudience
	}

	var claims Claims
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("decode oidc claims: %w", err)
	}

	claims.Subject = strings.TrimSpace(claims.Subject)
	claims.TenantID = strings.TrimSpace(claims.TenantID)

	if claims.Subject == "" {
		return nil, ErrMissingSubject
	}

	if claims.AuthenticationTime > 0 {
		authTime := time.Unix(claims.AuthenticationTime, 0)
		if authTime.After(now.Add(time.Minute)) {
			return nil, errors.New("authentication time is in the future")
		}
		if now.Sub(authTime) > maxAuthenticationAge {
			return nil, errors.New("authentication session is too old")
		}
	}

	return &claims, nil
}

func hasAudience(audiences []string, expected string) bool {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		return false
	}

	for _, audience := range audiences {
		if strings.TrimSpace(audience) == expected {
			return true
		}
	}

	return false
}