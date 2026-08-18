# ADR 0001: Single `app_user` DB role for Phase 1 (not per-module users)

**Status:** Accepted, Phase 1 only

## Decision
The monolith connects to PostgreSQL as one role, `app_user`, with CRUD grants
across all module schemas (`iam`, `academic`, `finance`, `ledger`,
`notifications`). RLS policies are all written `TO app_user`.

## Context
Technical Documentation §5.4 specifies a stronger model: each module
connects with its *own* database user, granted CRUD only on its own schema,
so a compromised or buggy `academic` code path physically cannot touch
`finance` tables even if application logic tries.

## Why we deviated (for now)
On Day 1-3, no module code exists yet. Standing up five separate DB roles
and wiring five separate connection strings/pools into a `main.go` that has
no modules to authenticate as five different things yet is premature -
there is nothing for the extra isolation to protect against until the
modules themselves exist.

## Alternatives considered
1. **Per-module roles from day one** - rejected for now: adds config/wiring
   complexity with zero present benefit, and the module boundaries (Go
   interfaces) that would make per-module roles meaningful don't exist yet.
2. **Single `app_user` for Phase 1, split later** (chosen) - matches the
   "operational simplicity until scale forces complexity" principle
   (Technical Documentation §2, principle 6).

## Trade-off
Until this is revisited, cross-module data access is enforced by RLS
(`school_id` isolation) and Go-level module boundaries only - NOT by
database-user privilege separation between modules. A bug in `academic`
code *could* theoretically issue a query against `finance` tables and
succeed at the DB layer, relying on the Go interface discipline (§5.3) not
being violated, rather than the DB refusing the query outright.

## Future implication
**Must revisit before Phase 2 extraction**, and should be revisited earlier
if the founding team wants defense-in-depth sooner. Migration path: create
one role per module (`iam_role`, `academic_role`, etc.), grant each only
its own schema, update `pkg/config` to hold one DSN per module, update
`pkg/db` connection setup accordingly. This is additive - no schema or RLS
policy changes required, only role/grant changes.
