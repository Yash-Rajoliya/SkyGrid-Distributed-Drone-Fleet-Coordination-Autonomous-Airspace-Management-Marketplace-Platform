package middleware

import (
	"context"
	"net/http"
	"strings"
)

type tenantContextKey struct{}

func Tenant(
	headerName string,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			claims, authenticated :=
				ClaimsFromContext(r.Context())

			if !authenticated || claims == nil {
				writeJSONError(
					w,
					http.StatusUnauthorized,
					"authentication context required",
				)
				return
			}

			tokenTenant := strings.TrimSpace(claims.TenantID)

			if tokenTenant == "" {
				writeJSONError(
					w,
					http.StatusForbidden,
					"token does not contain tenant context",
				)
				return
			}

			requestTenant := strings.TrimSpace(
				r.Header.Get(headerName),
			)

			if requestTenant == "" {
				requestTenant = tokenTenant
			}

			if requestTenant != tokenTenant &&
				!hasRole(claims.Roles, "platform_admin") {
				writeJSONError(
					w,
					http.StatusForbidden,
					"cross-tenant access denied",
				)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				tenantContextKey{},
				requestTenant,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func TenantIDFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(tenantContextKey{}).(string)
	return value, ok
}

func hasRole(roles []string, expected string) bool {
	for _, role := range roles {
		if strings.EqualFold(role, expected) {
			return true
		}
	}

	return false
}