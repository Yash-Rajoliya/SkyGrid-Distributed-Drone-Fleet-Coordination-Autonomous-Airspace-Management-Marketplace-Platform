package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type Claims struct {
	Subject  string   `json:"sub"`
	TenantID string   `json:"tenant_id"`
	Roles    []string `json:"roles"`
	Scopes   []string `json:"scopes"`
}

type Authenticator interface {
	Authenticate(
		ctx context.Context,
		token string,
	) (*Claims, error)
}

type authContextKey struct{}

func Auth(
	authenticator Authenticator,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if isPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			header := strings.TrimSpace(
				r.Header.Get("Authorization"),
			)

			if header == "" {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"missing authorization header",
				)
				return
			}

			const prefix = "Bearer "

			if !strings.HasPrefix(header, prefix) {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"invalid authorization scheme",
				)
				return
			}

			rawToken := strings.TrimSpace(
				strings.TrimPrefix(header, prefix),
			)

			if rawToken == "" {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"empty bearer token",
				)
				return
			}

			claims, err := authenticator.Authenticate(
				r.Context(),
				rawToken,
			)
			if err != nil {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"authentication failed",
				)
				return
			}

			if strings.TrimSpace(claims.Subject) == "" ||
				strings.TrimSpace(claims.TenantID) == "" {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"invalid authentication context",
				)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				authContextKey{},
				claims,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ClaimsFromContext(
	ctx context.Context,
) (*Claims, bool) {
	claims, ok := ctx.Value(authContextKey{}).(*Claims)
	return claims, ok
}

func isPublicPath(path string) bool {
	switch path {
	case "/healthz", "/readyz":
		return true
	default:
		return false
	}
}

func writeJSONError(
	w http.ResponseWriter,
	status int,
	message string,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(
		map[string]string{
			"error": message,
		},
	)
}

var _ = errors.New