package identity

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/temarilink/core/pkg/apiresponse"
)

type ctxKey string

const (
	claimsCtxKey ctxKey = "iam_claims"
	txCtxKey     ctxKey = "iam_tx"
)

// AuthMiddleware validates the JWT on every protected request and puts the
// parsed claims in context. Technical Documentation §6.1: "Every request
// passes through this module's middleware to verify who you are and what
// school you belong to before any other logic runs."
func AuthMiddleware(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "missing bearer token")
				return
			}
			tokenString := strings.TrimPrefix(header, "Bearer ")

			claims, err := ValidateAccessToken(jwtSecret, tokenString)
			if err != nil {
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "invalid or expired token")
				return
			}
			if claims.SchoolID == "" {
				// Belt-and-suspenders: Technical Documentation §6.1 is explicit
				// that a request with no school_id must be rejected outright,
				// never allowed through with an empty tenant context.
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "token missing school context")
				return
			}

			ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// statusCapturingWriter lets TenantMiddleware decide commit-vs-rollback
// based on the handler's actual response status, after the handler runs.
type statusCapturingWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusCapturingWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// TenantMiddleware opens one transaction for the whole request, sets
// app.current_school_id for that transaction only (Technical Documentation
// §12.3 - SET LOCAL/set_config, never session-scoped SET), and commits or
// rolls back based on the handler's response status. Must run AFTER
// AuthMiddleware (it reads claims.SchoolID from context).
func TenantMiddleware(conn *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(claimsCtxKey).(*Claims)
			if !ok {
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "no authenticated context")
				return
			}

			tx, err := conn.BeginTx(r.Context(), nil)
			if err != nil {
				apiresponse.WriteError(w, apiresponse.CodeInternalError, "could not start transaction")
				return
			}

			if _, err := tx.ExecContext(r.Context(),
				`SELECT set_config('app.current_school_id', $1, true)`, claims.SchoolID); err != nil {
				_ = tx.Rollback()
				apiresponse.WriteError(w, apiresponse.CodeInternalError, "could not set tenant context")
				return
			}

			ctx := context.WithValue(r.Context(), txCtxKey, tx)
			sw := &statusCapturingWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(sw, r.WithContext(ctx))

			if sw.status >= 400 {
				_ = tx.Rollback()
			} else if err := tx.Commit(); err != nil {
				// Response headers are already sent at this point (handler
				// wrote a 2xx), so we can only log - not change the response.
				// A future session should wire this into structured logging
				// (Technical Documentation §13.1) once that exists.
			}
		})
	}
}

func GetClaims(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(claimsCtxKey).(*Claims)
	return claims, ok
}

func GetTx(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txCtxKey).(*sql.Tx)
	return tx, ok
}

// RequirePermission enforces the fine-grained half of the two-layer RBAC
// check described in Technical Documentation §12.2: coarse role checks at
// the edge are not enough on their own (they can't know, e.g., whether
// this teacher is assigned to this specific class) - callers still combine
// this with resource-specific checks inside the handler/module itself.
func RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := GetClaims(r.Context())
			if !ok {
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "no authenticated context")
				return
			}
			for _, p := range claims.Permissions {
				if p == permission {
					next.ServeHTTP(w, r)
					return
				}
			}
			apiresponse.WriteError(w, apiresponse.CodeForbidden, "missing required permission: "+permission)
		})
	}
}
