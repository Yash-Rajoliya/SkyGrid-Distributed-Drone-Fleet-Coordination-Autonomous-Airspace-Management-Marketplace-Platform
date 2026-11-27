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

// Chain composes middlewares in execution order from first to last.
// Recommended gateway order: RequestID -> RateLimit -> Auth -> Tenant -> AuditLogger.
func Chain(
	h http.Handler,
	middlewares ...func(http.Handler) http.Handler,
) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		if middlewares[i] != nil {
			h = middlewares[i](h)
		}
	}
	return h
}

func Auth(
	authenticator Authenticator,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if err := r.Context().Err(); err != nil {
				writeContextError(w, err)
				return
			}

			if isPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			if authenticator == nil {
				writeJSONError(
					w,
					http.StatusInternalServerError,
					"authenticator not configured",
				)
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

			if len(header) < len(prefix) ||
				!strings.EqualFold(header[:len(prefix)], prefix) {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"invalid authorization scheme",
				)
				return
			}

			rawToken := strings.TrimSpace(header[len(prefix):])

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
				if ctxErr := r.Context().Err(); ctxErr != nil {
					writeContextError(w, ctxErr)
					return
				}
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"authentication failed",
				)
				return
			}

			if claims == nil ||
				strings.TrimSpace(claims.Subject) == "" ||
				strings.TrimSpace(claims.TenantID) == "" {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"invalid authentication context",
				)
				return
			}

			normalizedClaims := &Claims{
				Subject:  strings.TrimSpace(claims.Subject),
				TenantID: strings.TrimSpace(claims.TenantID),
				Roles:    claims.Roles,
				Scopes:   claims.Scopes,
			}

			ctx := context.WithValue(
				r.Context(),
				authContextKey{},
				normalizedClaims,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ClaimsFromContext(
	ctx context.Context,
) (*Claims, bool) {
	claims, ok := ctx.Value(authContextKey{}).(*Claims)
	return claims, ok && claims != nil
}

func isPublicPath(path string) bool {
	switch path {
	case "/healthz", "/readyz":
		return true
	default:
		return false
	}
}

func writeContextError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.DeadlineExceeded) {
		writeJSONError(w, http.StatusGatewayTimeout, "request deadline exceeded")
		return
	}
	writeJSONError(w, 499, "client closed request")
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