# TemariLink v4.0 Re-Plan
Status: DRAFT for founder review. Nothing in Phase 3+ is built against this yet -
this document is the plan, not a record of completed work.

Supersedes the payment/fintech framing in the Founding Proposal and Technical
Documentation v0.3.1 per Engineering Directive v4.0. Those documents remain
the source of truth for everything NOT explicitly changed below (RLS/tenant
isolation model, offline-first discipline, modular-monolith choice, outbox
pattern, Caddy/Postgres/Go stack).

---

## 1. What actually changes

| Area | Before (Tech Doc v0.3.1) | Now (Directive v4.0) |
|---|---|---|
| Business model | EdFinTech - payment routing is the revenue engine | Pure SaaS SMS - **no payments, no bank APIs, no NBE licensing path** |
| Finance module | Full invoice -> payment -> reconciliation pipeline | **Manual only** - bursars record payments received elsewhere; no gateway |
| Integrity Ledger | Hash-chained tamper-evident log, justified by financial trust story | **Recommend dropping the hash-chain machinery** - see §5 |
| Tenancy model | School = tenant, full stop | School = tenant **that also has a subscription/license/module-enablement record**, managed by a new Super Admin Platform |
| Internal comms | Postgres outbox -> single consumer (notifications) | Postgres outbox -> **Workflow Engine** -> orchestrates multi-step, multi-module chains |
| Module surface | Academic, Finance, Notifications, Payment, Ledger, Sync, IAM | Adds Admissions, Timetable, Assessments, Library, Inventory as first-class domain modules; adds a full **Platform Services** layer (11 named services) |

## 2. What is fully preserved, unchanged

- Modular monolith (directive explicitly reaffirms: "Modular Monolith architecture", "Never... Microservices")
- PostgreSQL + Row-Level Security for tenant isolation (proven working, zero reason to touch)
- Offline-first discipline (directive explicitly reaffirms this for attendance, grades, student lookup, timetable, announcements, parent dashboard)
- Postgres transactional outbox as the underlying durable event mechanism (the Workflow Engine sits ON TOP of this, doesn't replace it - still no Kafka)
- Caddy, Go, chi, JWT+bcrypt IAM - all stack choices stand
- Everything built in Phase 1 (DB/RLS foundation) and Phase 2 (IAM: users, roles, JWT, login/refresh, tenant-scoped middleware) - **zero rework required**, see §3

## 3. Mapping existing code onto the new architecture

`internal/iam` -> renamed to `internal/platform/identity`. The directive
names "Identity Service" and "Authorization (RBAC)" as two separate
platform services; **recommendation: keep them as one Go package for now**.
Every login already requires both (authenticate, then embed role/permissions
in the JWT), the two have never been called independently in this codebase,
and splitting a working, tested module into two purely to match two service
names on a list is complexity without a measurable benefit right now -
directive principle #1 ("Simplicity before complexity") and the "Do NOT
rewrite working code... only refactor when there is a measurable
architectural benefit" rule both argue against it. Revisit if a real caller
(e.g. the Workflow Engine checking a permission without a full login) ever
needs authz in isolation.

`internal/notifications` -> maps directly to "Notification Engine." No
rename needed, name already matches intent.

`internal/payment`, `internal/ledger` -> **descoped from the active build**,
kept as documented extension points only (doc.go updated, no logic
removed because none existed yet). Not deleted, per "preserve existing
folder structure when appropriate" - the directive's own Extensibility
section explicitly lists "Payment Gateway" and "Bank Integrations" as
future plug-in points for these exact modules.

`internal/academic`, `internal/sync` -> unchanged, still needed, still Phase 1 of the SMS build.

## 4. New package layout

```
internal/
  platform/              # cross-cutting services, shared by all 3 products
    identity/             # was iam/ - authn (JWT/bcrypt) + authz (RBAC)
    tenant/               # NEW - subscriptions, licensing, module enablement
    workflow/             # NEW - event-driven orchestration engine
    notification/         # was notifications/ - Telegram/SMS dispatch
    audit/                # NEW - plain structured audit log (see §5, replaces ledger's hash-chain ambition)
    reporting/            # NEW - shared query/aggregation engine; domain modules feed it
    storage/              # NEW - file uploads (documents, photos, report card PDFs)
    featureflag/          # NEW - per-tenant module on/off (backs Super Admin "Module Management")
    analytics/            # NEW - usage analytics (Super Admin) + later academic analytics
  academic/               # unchanged - students, classes, attendance, grades
  admissions/             # NEW - application/enrollment workflow (pre-academic)
  timetable/              # NEW - currently folded into academic; may stay there, see §6
  assessments/            # NEW - currently folded into academic; may stay there, see §6
  finance/                # SCOPE REDUCED - manual payment recording only, no gateway
  library/                # NEW
  inventory/              # NEW
  sync/                   # unchanged - offline conflict resolution
  payment/                # DESCOPED - extension point only, no active build
  ledger/                 # DESCOPED - see §5, likely superseded by platform/audit
```

## 5. Recommendation: drop the hash-chain Integrity Ledger

The hash-chained, tamper-evident audit log (Technical Documentation §6.5)
carried real operational complexity - per-school advisory locks to prevent
chain forks, daily anchoring jobs, an hourly verification tripwire - and it
was explicitly justified by the fintech trust story ("Shared
Responsibility, Absolute Visibility" tied to *payments*). With Finance now
manual-only, there is no automated financial mutation stream for a hash
chain to protect; a bursar's manually-entered payment record has the same
trust profile as any other manually-entered record (a grade, an attendance
correction).

**Recommendation:** replace it with a conventional structured audit log
(`platform/audit`) - who did what, to what, when, with a before/after diff
where relevant - logged synchronously with the mutating transaction, same
transactional-safety property, without the hash-chain cryptographic
machinery. This is a genuine simplification (directive principle #1) with
no loss of the property that actually matters day-to-day (attributability).
**This needs your sign-off, not just mine** - if there's a reason to keep
tamper-evidence (e.g. a future compliance requirement, or grade-integrity
disputes are a known pain point), say so and we keep the hash chain design
as-is; it's already fully specified and costs nothing to keep on the shelf.

## 6. Open question: does Timetable/Assessments need to be its own module now?

The directive lists Timetable and Assessments as first-class SMS
components, but they're currently modeled as part of `internal/academic`'s
scope (Technical Documentation §6.2 - timetables, grade entries all live
there). Splitting them into separate packages now, before either has any
code, is cheap - but so is leaving them inside `academic` until one
actually needs independent scaling/ownership (directive principle: modules
extracted "when there is a measurable architectural benefit," and DDD
generally argues against splitting a bounded context prematurely).
**Recommendation: keep them inside `internal/academic` for Phase 0**,
revisit if/when a dedicated team member owns exam scheduling independently
of the core roster/attendance/grades flow. Flag if you disagree.

## 7. Tenant / Licensing model sketch (for Super Admin Platform)

`iam.schools` is NOT duplicated or renamed - it already IS the tenant
record (id, name, code, contact info). New tables, owned by
`platform/tenant`, extend it rather than replace it:

```sql
-- sketch only, not yet migrated
platform.subscriptions (
    id, school_id REFERENCES iam.schools,
    plan_code,            -- e.g. 'free', 'pilot', 'standard'
    status,                -- active, trial, suspended, cancelled
    starts_at, ends_at,
    created_at, updated_at
)

platform.tenant_modules (
    id, school_id REFERENCES iam.schools,
    module_code,           -- 'academic', 'library', 'inventory', ...
    is_enabled,
    enabled_at, enabled_by
)
```

This gives Super Admin "Module Management" a real backing table (feature-flag-per-tenant,
not a global on/off), and "Licensing/Subscription Management" a home, without
touching the already-tested `iam.schools`/RLS model at all.

## 8. Workflow Engine design sketch

Builds on the existing outbox pattern (kept as-is) rather than replacing it:

- **Trigger:** a domain event lands in the outbox (unchanged mechanism)
- **NEW:** `platform/workflow` registers named `WorkflowDefinition`s keyed by
  event type, each an ordered list of `Step`s (a Go function + a name for
  logging/retry)
- The outbox poller, on picking up an event, looks up any registered
  workflow(s) for that event type and executes their steps in order,
  in-process (still just Go function calls - no new transport, matches
  "operational simplicity until scale forces complexity")
- Each step is individually idempotent and independently retryable; a
  failed step doesn't roll back already-completed steps (matches the
  directive's own example: ID generation succeeding doesn't need to be
  undone if the Library Profile step fails - it retries that step alone)
- Workflow run state (which steps completed) persisted so a crash mid-workflow
  resumes rather than restarts from step 1

Example concretely wired once Admissions exists:
`student.registered` -> [GenerateStudentID, CreateLibraryProfile, CreateFinanceProfile(manual-mode), NotifyParent, AuditLog, AnalyticsEvent]

## 9. Definition of Done (applies to every feature from here on)

Per the directive's Implementation Standard, before any feature is
considered complete: business requirements stated, technical design
written, DB changes migrated, API endpoints documented, validation rules
enforced, authorization rules enforced, domain events published, workflow
integration wired (if applicable), notification integration wired (if
applicable), audit logging present, unit tests, integration tests,
documentation updated. This is now the bar for Phase 3 onward - Phase 1/2
work will be retrofitted with unit tests as part of the next coding session
(currently has integration-style verification via scripts, not Go unit
tests - a gap worth closing).

## 10. Revised phase sequence (proposed, needs your confirmation)

Keeping the original wedge logic from the Founding Proposal (fast, free,
narrow-but-valuable adoption wedge before broadening) rather than building
all ten SMS components in parallel:

1. **Platform foundation** (mostly done): RLS/DB, Identity+Authz, Tenant
   service (subscriptions/module-enablement tables, built default-open -
   see `internal/platform/tenant/doc.go`), Audit service (built, pending
   sign-off per §5 - see `internal/platform/audit/doc.go`) - remaining:
   minimal Workflow Engine skeleton
2. **Academic core + offline Teacher PWA**: students, classes, attendance, grades (as originally sequenced) - this remains the adoption wedge
3. **Notification Engine + parent-facing surfaces**: Telegram bot, Parent PWA - unchanged from original plan
4. **Admissions**: pre-academic enrollment workflow, first real consumer of the Workflow Engine end-to-end
5. **Finance (manual)**: fee structures + manual payment recording, no gateway
6. **Library, Inventory, Assessments-as-distinct-module (if warranted per §6), Reporting/Analytics buildout**
7. **Super Admin Platform**: tenant management UI, licensing/subscription UI, module management UI, usage analytics dashboard

Open question for you: does this sequence match your priorities, or does
Admissions/Super Admin need to move earlier (e.g. if you're demoing to
investors/schools and licensing management matters sooner than Phase 4)?

---

## Summary of decisions needing your explicit sign-off

1. Drop the hash-chain Integrity Ledger in favor of a plain structured audit log? (§5)
2. Keep Identity+Authorization merged as one package for now? (§3)
3. Keep Timetable/Assessments inside `academic` rather than splitting now? (§6)
4. Does the phase sequence in §10 match your priorities?
