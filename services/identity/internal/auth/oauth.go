package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

var (
	ErrInvalidOAuthState = errors.New("invalid oauth state")
	ErrMissingCode       = errors.New("missing authorization code")
)

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string

	Endpoint oauth2.Endpoint
}

type OAuthService struct {
	config oauth2.Config
}

func NewOAuthService(cfg OAuthConfig) *OAuthService {
	endpoint := cfg.Endpoint

	if endpoint.AuthURL == "" {
		endpoint.AuthURL = "https://identity.example.com/oauth2/authorize"
	}

	if endpoint.TokenURL == "" {
		endpoint.TokenURL = "https://identity.example.com/oauth2/token"
	}

	return &OAuthService{
		config: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       append([]string(nil), cfg.Scopes...),
			Endpoint:     endpoint,
		},
	}
}

func (s *OAuthService) AuthorizationURL(state string) (string, error) {
	if strings.TrimSpace(state) == "" {
		return "", ErrInvalidOAuthState
	}

	return s.config.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
	), nil
}

func (s *OAuthService) Exchange(
	ctx context.Context,
	code string,
) (*oauth2.Token, error) {
	if strings.TrimSpace(code) == "" {
		return nil, ErrMissingCode
	}

	if ctx == nil {
		return nil, errors.New("context must not be nil")
	}

	token, err := s.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("oauth code exchange: %w", err)
	}

	if !token.Valid() {
		return nil, errors.New("oauth provider returned invalid token")
	}

	return token, nil
}

func (s *OAuthService) RefreshToken(
	ctx context.Context,
	refreshToken string,
) (*oauth2.Token, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, errors.New("refresh token is required")
	}

	if ctx == nil {
		return nil, errors.New("context must not be nil")
	}

	token := &oauth2.Token{
		RefreshToken: refreshToken,
		Expiry:       time.Now().Add(-time.Minute),
	}

	source := s.config.TokenSource(ctx, token)

	refreshed, err := source.Token()
	if err != nil {
		return nil, fmt.Errorf("refresh oauth token: %w", err)
	}

	return refreshed, nil
}

func GenerateState() (string, error) {
	raw := make([]byte, 32)

	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate oauth state: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func ValidateRedirectURL(
	registered string,
	callback string,
) error {
	registeredURL, err := url.Parse(registered)
	if err != nil {
		return fmt.Errorf("parse registered redirect url: %w", err)
	}

	callbackURL, err := url.Parse(callback)
	if err != nil {
		return fmt.Errorf("parse callback redirect url: %w", err)
	}

	if registeredURL.Scheme != callbackURL.Scheme ||
		registeredURL.Host != callbackURL.Host ||
		registeredURL.Path != callbackURL.Path {
		return ErrInvalidOAuthState
	}

	return nil
}