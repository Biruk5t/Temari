// Package tenant backs the Super Admin Platform's Tenant Management,
// Licensing, Subscription Management, and Module Management (Engineering
// Directive v4.0). iam.schools remains the tenant identity record - this
// package does NOT duplicate it, only extends it (subscriptions, per-tenant
// module enablement). See docs/ARCHITECTURE_V4_REPLAN.md §7 for the schema
// sketch this implements and migrations/008_platform_tenant.sql for the
// tables.
//
// Default-open by design: a school with no subscriptions.md row and no
// tenant_modules row for a given module is treated as having an active
// subscription and every module enabled (see service.go). This is
// deliberate, not an oversight - Super Admin Platform (the thing that would
// actually create these rows) is not built yet (phase 7 in the re-plan's
// §10 sequence), so every existing and near-term school has no rows here at
// all. A default-closed policy would lock every current school out of
// everything the moment this package is wired into a request path. Revisit
// the default once Super Admin Platform exists to backfill real records for
// every school before the policy flips.
//
// No HTTP handlers of its own yet beyond the read-only
// ListEnabledModulesHandler (proves the middleware chain the same way
// identity.WhoAmIHandler proves auth+tenant-context work) - the
// CRUD/management surface belongs to the Super Admin Platform, which this
// package doesn't attempt to build ahead of schedule.
package tenant
