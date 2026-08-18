# TemariLink Core

Modular Go monolith for TemariLink, an SMS (School Management System) SaaS
platform for Ethiopian private schools. **As of Engineering Directive v4.0,
this is a pure SaaS SMS - no payments, no bank integration.** Payment/bank
work is descoped to a documented future extension point; see
`docs/ARCHITECTURE_V4_REPLAN.md` for the full re-plan and what changed from
the original EdFinTech framing.

Source of truth, in order: `docs/ARCHITECTURE_V4_REPLAN.md` (current),
then the original Founding Proposal / Strategic Implementation Plan /
Technical Documentation v0.3.1 for anything the re-plan doesn't explicitly
override (RLS/tenant model, offline-first discipline, modular-monolith
choice, stack decisions).

**Status:** Phase 1 (platform foundation) is now substantially built:
Identity (users/roles/JWT/bcrypt/login/refresh, tenant-scoped middleware),
Tenant (subscriptions + per-tenant module enablement, default-open), and
Audit (structured audit log, wired into login as the first real consumer)
are all built and mounted in `cmd/server/main.go`. See `docs/adrs/` for two
environment-driven, reversible deviations. Restructured onto the v4.0
package layout (`internal/platform/` for cross-cutting services, business
domain modules at `internal/` top-level) - see
`docs/ARCHITECTURE_V4_REPLAN.md` §3-4.

Per §10's revised phase sequence, "Platform foundation" now has only the
Workflow Engine skeleton left before Phase 2 (Academic core + offline
Teacher PWA) can start. The Audit package is still **pending founder
sign-off** on §5 (drop the hash-chain Integrity Ledger?) - it's built and
wired in because the re-plan says that choice costs nothing to keep on the
shelf either way, not because the decision has been made for you.

## Quickstart (local dev, no Docker)

Requires: Go 1.22+, PostgreSQL 15+, Caddy 2.x.

```bash
# 1. Create the database and app_user role, apply migrations in order
sudo -u postgres psql -c "CREATE DATABASE temarilink_db;"
for f in migrations/*.sql; do sudo -u postgres psql -d temarilink_db -f "$f"; done

# 2. Verify tenant isolation actually works before trusting anything else
./scripts/test_rls_isolation.sh

# 3. Build and run the monolith
export DB_HOST=localhost DB_PORT=5432 DB_NAME=temarilink_db \
       DB_USER=app_user DB_PASSWORD=dev_only_change_me HTTP_ADDR=:8080
go build -o bin/server ./cmd/server
./bin/server &

# 4. Run Caddy in front of it (dev config, no TLS/domain needed)
caddy run --config Caddyfile.dev --adapter caddyfile &

curl http://localhost:2015/health
# {"status":"ok","database":"ok"}
```

## Quickstart (Docker Compose)

`docker-compose.yml` and `Dockerfile` are provided but **not yet tested**
(no Docker daemon in the environment this was built in - test before relying
on it):

```bash
cp .env.example .env   # fill in real passwords
docker compose up --build
```

## Repository layout

```
cmd/server/                entrypoint (main.go)
internal/platform/         cross-cutting services (v4.0 layout):
  identity/                  auth: users/roles/JWT/bcrypt/login/refresh (built)
  tenant/                    subscriptions, module enablement (built - default-open, see doc.go)
  audit/                     structured audit log, pending founder sign-off on §5 (built, wired into identity login)
  notification/              Telegram/SMS dispatch (not yet implemented)
  workflow/                  event-driven orchestration engine (not yet implemented - next up)
  reporting/, storage/, featureflag/, analytics/   (not yet implemented)
internal/                  business domain modules:
  academic/                  students, classes, attendance, grades (not yet implemented)
  admissions/, library/, inventory/   (not yet implemented)
  finance/                   MANUAL payment recording only (not yet implemented)
  sync/                      offline conflict resolution (not yet implemented)
  payment/, ledger/          DESCOPED - extension points only, see doc.go
pkg/                       shared, domain-agnostic code (config, db, apiresponse)
migrations/                 SQL migrations, applied in numeric order
scripts/                    test_rls_isolation.sh - the tenant-isolation CI check
docs/adrs/                  Architecture Decision Records
docs/ARCHITECTURE_V4_REPLAN.md   the current source of truth for scope/architecture
Caddyfile                   production reverse-proxy config
Caddyfile.dev                local dev reverse-proxy config (no TLS)
```

## What's built vs. not yet

**Built and verified in this sandbox:**
- PostgreSQL schemas per module (`iam`, `academic`, `finance`, `ledger`,
  `notifications`)
- `iam.schools` (tenant root table)
- Row-Level Security enforced for a non-superuser role (`app_user`),
  proven with `scripts/test_rls_isolation.sh` (3/3 checks passing)
- Go modular-monolith skeleton with all seven `internal/` module
  boundaries documented (empty, ready for Phase 2+ implementation)
- `pkg/db` tenant-context helper (`WithSchoolContext`, using
  `SET LOCAL`-equivalent `set_config(..., true)` scoped per-transaction,
  per Technical Documentation §12.3)
- `cmd/server/main.go` - compiles, connects to Postgres as `app_user`,
  serves `/health`
- Caddy reverse proxy in front of the Go server, both dev and production
  Caddyfiles

**Built and mounted in `main.go`'s `chi` router:**
- `internal/platform/identity`: users/roles/permissions schema (RLS-protected),
  bcrypt password hashing, JWT issuance/validation, opaque hashed refresh
  tokens with rotation, `chi`-compatible auth + tenant-context + RBAC
  middleware, login/refresh/whoami handlers.
- `internal/platform/tenant`: `platform.subscriptions` +
  `platform.tenant_modules` tables (migration 008), repository/service
  layer (`IsSubscriptionActive`, `IsModuleEnabled` - both default-open when
  no row exists, see package doc comment for why), `RequireActiveSubscription`
  / `RequireModule` middleware (built, available, **not yet mounted** as
  enforcement - see `internal/platform/tenant/middleware.go`), and a
  read-only `/me/modules` endpoint that proves the chain end-to-end the same
  way `/whoami` does.
- `internal/platform/audit`: `platform.audit_log` table (migration 009,
  pending founder sign-off per `docs/ARCHITECTURE_V4_REPLAN.md` §5),
  `Log` (rides an existing tx) and `LogStandalone` (opens its own tx, for
  events that must survive a rollback - e.g. a failed login) entry points.
  First consumer wired: `internal/platform/identity`'s `Login` now writes
  `auth.login.success` / `auth.login.failed` audit rows.

Go unit tests exist for everything that doesn't require a live Postgres
connection (JWT, password hashing, middleware, tenant's default-open policy
function, audit's validation logic) - `go test ./...`. Nothing in this
sandbox has an actual Go toolchain/Postgres/Docker available to run them
against a live database; that verification is still the next concrete step
before trusting any of this beyond code review, same caveat the Phase 1/2
work already carried.

**Explicitly NOT built yet** (see `docs/ARCHITECTURE_V4_REPLAN.md` §10 for
the revised phase sequence, pending your confirmation):
- Academic module + Teacher PWA
- Workflow Engine + Notification Engine + Telegram bot
- Admissions (first real Workflow Engine consumer)
- Finance (manual payment recording)
- Library, Inventory, Reporting/Analytics buildout
- Super Admin Platform (Tenant/Licensing/Module Management UI)

## Known blockers / environment notes

- **Caddy's `rate_limit` directive** in the production `Caddyfile` requires
  the `caddy-ratelimit` plugin, which is not in the stock `apt` Caddy
  package used here. Needs `xcaddy` build or a different rate-limiting
  approach before production use.
- **`docker-compose.yml` / `Dockerfile` are untested** - no Docker daemon
  was available in the sandbox this was built in.
- See `docs/adrs/0002-lib-pq-instead-of-pgx-in-sandbox.md` for why the
  driver is `lib/pq`, not `pgx/v5` as the Technical Documentation specifies.
