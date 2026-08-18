# Engineering Review — Platform Foundation increment (Tenant + Audit)

Date: 2026-08-11
Base: `temarilink-core-updated.tar.gz` (Phase 1/2: DB/RLS + Identity, built and mounted)
This increment: `internal/platform/tenant`, `internal/platform/audit`, wiring into `identity.Login` and `cmd/server/main.go`

## Completed work

- **`internal/platform/tenant`** (migration `008_platform_tenant.sql`): `platform.subscriptions` and
  `platform.tenant_modules` tables, RLS-protected with the same `school_isolation` policy pattern used
  everywhere else in this system. Repository + service layer (`GetCurrentSubscription`, `IsSubscriptionActive`,
  `GetTenantModule`/`ListTenantModules`, `IsModuleEnabled`), `RequireActiveSubscription` / `RequireModule`
  middleware (built, not yet mounted as enforcement — see below), and a read-only `/me/modules` endpoint
  mounted in `main.go` that proves the chain end-to-end, the same role `/whoami` already plays for Identity.
- **`internal/platform/audit`** (migration `009_platform_audit.sql`): `platform.audit_log` table, same RLS
  pattern. `Log` (rides an existing tx) and `LogStandalone` (opens its own tx — for events, like a failed
  login, whose enclosing transaction is about to roll back) entry points. Wired into
  `internal/platform/identity`'s `Login` as the first real consumer: `auth.login.success` and
  `auth.login.failed` are now recorded.
- Unit tests for everything that doesn't require a live database (tenant's `isUsableStatus`, audit's
  `validate`/`marshalNullable`) — `go test ./...` once a Go toolchain is available.
- `README.md` and `docs/ARCHITECTURE_V4_REPLAN.md` updated to reflect actual status (the prior README was
  stale — it said IAM router-wiring was still pending; it was already done).

## Architecture compliance

- Followed the re-plan's own §7 schema sketch for `platform.subscriptions` / `platform.tenant_modules`
  essentially as written.
- Matched existing conventions exactly: schema-per-module, `school_isolation` RLS policy with the
  `NULLIF(current_setting(...), '')` fail-closed pattern, numbered migrations, `apiresponse` envelope,
  doc-comment-heavy style explaining *why*, not just *what*.
- Matched `internal/platform/identity`'s specific discipline of relying entirely on RLS for tenant scoping
  rather than adding a redundant `WHERE school_id = $1` — this required a follow-up pass to bring
  `tenant`'s read functions in line after an initial draft that didn't.
- Two implementation details required real engineering judgment rather than direct convention-copying, and
  are called out in code comments: (1) an optional UUID column (`actor_user_id`) is nulled out in Go, not
  via `NULLIF($n,'')` in SQL, to avoid a Postgres parameter-type-inference gap that only reliably resolves
  with an explicit cast; (2) JSONB parameters are bound as Go `string`, not `[]byte`, because `lib/pq` binds
  `[]byte` as `bytea`, which has no implicit cast to `jsonb`.
- Both new platform services are **default-open** (no subscription/module row ⇒ treated as active/enabled).
  This is a deliberate, documented choice, not an oversight: Super Admin Platform — the thing that would
  create these rows — isn't built yet, so default-closed would lock out every existing school the moment
  this code is wired into a blocking path. Flagged in `doc.go` for revisit once Super Admin Platform exists.

## Technical debt / open items

1. **Audit is still pending your sign-off** per `ARCHITECTURE_V4_REPLAN.md` §5 (drop the hash-chain
   Integrity Ledger in favor of this plain structured log?). Built and wired in because the re-plan says
   that choice "costs nothing to keep on the shelf" either way — not because the decision has been made.
2. `RequireActiveSubscription` / `RequireModule` middleware exist but are **not mounted** anywhere yet.
   Mounting them today would be a no-op (default-open, no data to enforce against) plus an extra DB
   round-trip per request. Left for the first real consumer to opt into.
3. Super Admin cross-tenant access to `platform.subscriptions`/`platform.tenant_modules` is an **open
   design question**, flagged directly in the migration comment — the current RLS policy only allows a
   school to see its own rows, and Super Admin will need a different access pattern (not guessed at here).
4. None of this has been compiled or run. **No Go toolchain, Postgres, or Docker is available in this
   sandbox** (same limitation the original build session hit) — this was built and reviewed by hand,
   carefully cross-checked against existing working code, but `go build ./...` and
   `scripts/test_rls_isolation.sh` against a real database are still the next concrete step before trusting
   any of this beyond code review.

## Risks

- Because this wasn't compiled, there's a nonzero chance of a typo-level compile error slipping through
  despite the manual review. Run `go build ./... && go vet ./... && go test ./...` first thing.
- `platform.subscriptions`/`platform.tenant_modules` RLS policies (like every other RLS-protected table in
  this system) have no path for a superuser/cross-tenant reader yet — worth remembering before anyone starts
  Super Admin Platform work against these tables.

## Suggestions

- Run the new migrations (008, 009) against a real Postgres instance and re-run
  `scripts/test_rls_isolation.sh`, then add an equivalent isolation check for `platform.subscriptions` /
  `platform.tenant_modules` / `platform.audit_log` the same way it already exists for `iam.users` /
  `iam.user_roles`.
- Get the founder sign-off this increment flagged (audit vs. hash-chain ledger) closed out — it's the last
  open item blocking the audit story from being "the" answer instead of "the recommended answer."

## Next recommended milestone

Per `ARCHITECTURE_V4_REPLAN.md` §10, Phase 1 (Platform foundation) has one piece left: a **minimal Workflow
Engine skeleton** on top of the Postgres outbox pattern. Note the outbox table itself doesn't exist yet
either (`notifications` schema was created in migration 001 but has no tables in it yet) — that's part of
the same next increment. After that, §10 moves to Phase 2: **Academic core + offline Teacher PWA**
(students, classes, attendance, grades), which is the project's adoption wedge.
