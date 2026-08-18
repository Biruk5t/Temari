package tenant

import (
	"net/http"

	"github.com/temarilink/core/internal/platform/identity"
	"github.com/temarilink/core/pkg/apiresponse"
)

// RequireActiveSubscription and RequireModule both read the tenant-scoped
// tx and claims that identity.AuthMiddleware + identity.TenantMiddleware
// already put in context (via their exported GetClaims/GetTx accessors),
// exactly the way internal/platform/identity/handlers.go's WhoAmIHandler
// does. Both middlewares MUST be mounted after those two.
//
// NEITHER is wired into cmd/server/main.go yet. Doing so today would mean
// every existing school - all of which have zero rows in
// platform.subscriptions and platform.tenant_modules, since Super Admin
// Platform (the thing that creates those rows) isn't built - sails through
// on the default-open policy anyway, so mounting them now would add a
// database round-trip per request for a check that can't currently reject
// anyone. Left available for the first real consumer (a business module
// that wants module-gating) to opt into per-route, rather than forced
// globally ahead of there being real subscription/module data to enforce
// against.

// RequireActiveSubscription blocks the request with 403 if the
// authenticated school's current subscription is not usable (see
// IsSubscriptionActive - default-open when no subscription row exists).
func RequireActiveSubscription(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only need to confirm a tenant context exists here, not the
		// claims themselves - IsSubscriptionActive relies entirely on the
		// tx's RLS scoping (see service.go), so schoolID never leaves the
		// database layer.
		if _, ok := identity.GetClaims(r.Context()); !ok {
			apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "no authenticated context")
			return
		}
		tx, ok := identity.GetTx(r.Context())
		if !ok {
			apiresponse.WriteError(w, apiresponse.CodeInternalError, "no tenant-scoped transaction in context")
			return
		}

		active, err := IsSubscriptionActive(r.Context(), tx)
		if err != nil {
			apiresponse.WriteError(w, apiresponse.CodeInternalError, "could not check subscription status")
			return
		}
		if !active {
			apiresponse.WriteError(w, apiresponse.CodeForbidden, "subscription is not active for this school")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequireModule blocks the request with 403 if moduleCode is explicitly
// disabled for the authenticated school (see IsModuleEnabled -
// default-open when no enablement row exists).
func RequireModule(moduleCode string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Same reasoning as RequireActiveSubscription above: only the
			// presence of claims matters here, not their content.
			if _, ok := identity.GetClaims(r.Context()); !ok {
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "no authenticated context")
				return
			}
			tx, ok := identity.GetTx(r.Context())
			if !ok {
				apiresponse.WriteError(w, apiresponse.CodeInternalError, "no tenant-scoped transaction in context")
				return
			}

			enabled, err := IsModuleEnabled(r.Context(), tx, moduleCode)
			if err != nil {
				apiresponse.WriteError(w, apiresponse.CodeInternalError, "could not check module enablement")
				return
			}
			if !enabled {
				apiresponse.WriteError(w, apiresponse.CodeForbidden, "module \""+moduleCode+"\" is not enabled for this school")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
