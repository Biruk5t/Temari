// Command server is the TemariLink Core monolith entrypoint.
//
// Phase 1 (platform foundation) status: identity (login/refresh/whoami) and
// tenant (/me/modules) mounted behind chi, proving the full
// AuthMiddleware -> TenantMiddleware -> RLS chain works end-to-end, now for
// two platform services. audit is wired in as a consumer (see
// internal/platform/identity/service.go's Login) rather than exposing its
// own routes yet. Business modules (academic, admissions, finance, ...) are
// still empty package boundaries - see docs/ARCHITECTURE_V4_REPLAN.md §10.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/temarilink/core/internal/platform/identity"
	"github.com/temarilink/core/internal/platform/tenant"
	"github.com/temarilink/core/pkg/config"
	"github.com/temarilink/core/pkg/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	conn, err := db.Open(cfg.DSN())
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer conn.Close()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/health", healthHandler(conn))

	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", identity.LoginHandler(conn, cfg.JWTSecret))
		r.Post("/refresh", identity.RefreshHandler(conn, cfg.JWTSecret))
	})

	r.Group(func(r chi.Router) {
		r.Use(identity.AuthMiddleware(cfg.JWTSecret))
		r.Use(identity.TenantMiddleware(conn))
		r.Get("/whoami", identity.WhoAmIHandler())

		// Same "proves the chain works" role as /whoami - see
		// internal/platform/tenant/handlers.go. tenant.RequireActiveSubscription
		// and tenant.RequireModule exist but are deliberately NOT mounted
		// here yet; see internal/platform/tenant/middleware.go for why.
		r.Get("/me/modules", tenant.ListEnabledModulesHandler())
	})

	log.Printf("temarilink core listening on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, r); err != nil {
		log.Fatalf("server: %v", err)
	}
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

func healthHandler(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		resp := healthResponse{Status: "ok", Database: "ok"}
		if err := conn.PingContext(ctx); err != nil {
			resp.Status = "degraded"
			resp.Database = "unreachable"
			w.WriteHeader(http.StatusServiceUnavailable)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}
