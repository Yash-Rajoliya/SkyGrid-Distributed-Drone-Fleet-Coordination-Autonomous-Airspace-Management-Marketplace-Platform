package middleware

import (
	"context"
	"net/http"
	"strings"
)

type tenantContextKey struct{}

const defaultTenantHeader = "X-Tenant-ID"

func Tenant(
	headerName string,
) func(http.Handler) http.Handler {
	if strings.TrimSpace(headerName) == "" {
		headerName = defaultTenantHeader
	}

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

			r.Header.Set(defaultTenantHeader, requestTenant)

			ctx := context.WithValue(
				r.Context(),
				tenantContextKey{},
				requestTenant,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantContextKey{}, strings.TrimSpace(tenantID))
}

func TenantIDFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(tenantContextKey{}).(string)
	return value, ok && strings.TrimSpace(value) != ""
}

func hasRole(roles []string, expected string) bool {
	for _, role := range roles {
		if strings.EqualFold(strings.TrimSpace(role), expected) {
			return true
		}
	}

	return false
}