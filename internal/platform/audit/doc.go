// Package audit is the conventional structured audit log recommended in
// docs/ARCHITECTURE_V4_REPLAN.md §5 as a replacement for the hash-chained
// Integrity Ledger (see internal/ledger) - PENDING FOUNDER SIGN-OFF, see
// migrations/009_platform_audit.sql for the full rationale and caveat.
//
// Usage pattern:
//
//   - Inside a handler that already has a tenant-scoped tx (e.g. anything
//     behind identity.TenantMiddleware): call Log with that tx, so the
//     audit row commits or rolls back atomically with whatever it's
//     recording. This is the preferred path for anything that succeeds.
//
//   - For an event that needs recording even though the operation it
//     describes failed and its own transaction is about to roll back (e.g.
//     a failed login attempt - see internal/platform/identity/service.go),
//     call LogStandalone instead. It opens its own short-lived
//     tenant-scoped transaction so the audit entry survives independently
//     of the outcome it's describing. It is deliberately best-effort: a
//     failure to write an audit entry must never be allowed to mask or
//     replace the original error the caller is already returning.
package audit
