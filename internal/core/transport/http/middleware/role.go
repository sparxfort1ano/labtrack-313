package middleware

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
)

const RoleCookie = "role"

type roleKey struct{}

// Role reads the role cookie into the request context.
// Missing or invalid value means the least privileged role.
func Role() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := domain.RoleUser
			if c, err := r.Cookie(RoleCookie); err == nil && domain.Role(c.Value).Valid() {
				role = domain.Role(c.Value)
			}
			ctx := context.WithValue(r.Context(), roleKey{}, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RoleFromContext(ctx context.Context) domain.Role {
	if role, ok := ctx.Value(roleKey{}).(domain.Role); ok {
		return role
	}
	return domain.RoleUser
}

// Require guards a single route: allowed is a predicate over the role,
// e.g. middleware.Require(domain.Role.CanManageTickets).
func Require(allowed func(domain.Role) bool) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := RoleFromContext(r.Context())
			if !allowed(role) {
				response.Error(w, r, fmt.Errorf("role %q: %w", role, errs.ErrForbidden), "access denied")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
