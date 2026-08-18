package tenant

import (
	"errors"
	"net/http"

	"github.com/temarilink/core/internal/platform/identity"
	"github.com/temarilink/core/pkg/apiresponse"
)

// ListEnabledModulesHandler is a deliberately minimal PROTECTED endpoint,
// same role as identity.WhoAmIHandler: it proves
// AuthMiddleware -> TenantMiddleware -> this package's RLS-scoped query
// works end-to-end, ahead of there being a real Super Admin Platform to
// manage this data. Returns the explicit enablement rows for the
// authenticated school (which will be an empty list for effectively every
// school right now - see doc.go's default-open note) plus the current
// subscription status if one exists.
func ListEnabledModulesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := identity.GetClaims(r.Context())
		if !ok {
			apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "no claims in context")
			return
		}
		tx, ok := identity.GetTx(r.Context())
		if !ok {
			apiresponse.WriteError(w, apiresponse.CodeInternalError, "no tenant-scoped transaction in context")
			return
		}

		modules, err := ListTenantModules(r.Context(), tx)
		if err != nil {
			apiresponse.WriteError(w, apiresponse.CodeInternalError, "query failed")
			return
		}

		resp := map[string]interface{}{
			"school_id":            claims.SchoolID,
			"explicit_module_rows": modules,
			"subscription_status":  nil,
		}

		sub, err := GetCurrentSubscription(r.Context(), tx)
		switch {
		case err == nil:
			resp["subscription_status"] = sub.Status
		case errors.Is(err, ErrNotFound):
			// Left as nil - "no subscription row" is a valid, expected
			// state right now (see doc.go), not an error to surface as one.
		default:
			apiresponse.WriteError(w, apiresponse.CodeInternalError, "query failed")
			return
		}

		apiresponse.WriteData(w, http.StatusOK, resp)
	}
}
