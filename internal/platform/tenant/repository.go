package tenant

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type SubscriptionRecord struct {
	ID        string
	SchoolID  string
	PlanCode  string
	Status    string
	StartsAt  time.Time
	EndsAt    sql.NullTime
	CreatedAt time.Time
	UpdatedAt time.Time
}

// GetCurrentSubscription must be called inside a transaction that already
// has app.current_school_id set (via db.WithSchoolContext or
// identity.TenantMiddleware) - it relies ENTIRELY on RLS to scope the
// lookup, deliberately not also filtering by school_id in the WHERE clause,
// same discipline internal/platform/identity/repository.go's
// GetUserByPhone documents: the database enforces the tenant boundary, not
// application code that could have a forgotten or wrong clause.
//
// "Current" means the newest row by starts_at (see migration
// 008_platform_tenant.sql's comment on why history isn't collapsed to a
// single row) - not filtered by status, so a caller can see e.g. a
// 'cancelled' row and decide what that means, rather than this query
// silently deciding "no active subscription" == "no subscription exists".
func GetCurrentSubscription(ctx context.Context, tx *sql.Tx) (*SubscriptionRecord, error) {
	row := tx.QueryRowContext(ctx, `
		SELECT id, school_id, plan_code, status, starts_at, ends_at, created_at, updated_at
		FROM platform.subscriptions
		ORDER BY starts_at DESC
		LIMIT 1`)

	var s SubscriptionRecord
	if err := row.Scan(&s.ID, &s.SchoolID, &s.PlanCode, &s.Status, &s.StartsAt, &s.EndsAt, &s.CreatedAt, &s.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

// CreateSubscription inserts a new subscription row (a new plan, a renewal,
// or a status change tracked as history rather than an in-place update -
// see the "not collapsed to a single row" note in the migration). Intended
// for the future Super Admin Platform; unused by any request path yet.
func CreateSubscription(ctx context.Context, tx *sql.Tx, schoolID, planCode, status string, startsAt time.Time, endsAt sql.NullTime) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		INSERT INTO platform.subscriptions (school_id, plan_code, status, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`, schoolID, planCode, status, startsAt, endsAt).Scan(&id)
	return id, err
}

type TenantModuleRecord struct {
	ID         string
	SchoolID   string
	ModuleCode string
	IsEnabled  bool
	EnabledAt  time.Time
	EnabledBy  sql.NullString
}

// GetTenantModule looks up the explicit enablement row for moduleCode, if
// one exists, relying entirely on RLS for tenant scoping (same discipline
// as GetCurrentSubscription above - no redundant WHERE school_id). A
// missing row is ErrNotFound, not "disabled" - the default-open policy (see
// doc.go) is a decision for the service layer to make, not something baked
// into the repository query.
func GetTenantModule(ctx context.Context, tx *sql.Tx, moduleCode string) (*TenantModuleRecord, error) {
	row := tx.QueryRowContext(ctx, `
		SELECT id, school_id, module_code, is_enabled, enabled_at, enabled_by
		FROM platform.tenant_modules
		WHERE module_code = $1`, moduleCode)

	var m TenantModuleRecord
	if err := row.Scan(&m.ID, &m.SchoolID, &m.ModuleCode, &m.IsEnabled, &m.EnabledAt, &m.EnabledBy); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

// ListTenantModules returns every explicit enablement row for the tenant
// (again: absence of a row is not represented here, see doc.go). Relies
// entirely on RLS for tenant scoping, same discipline as the rest of this
// file.
func ListTenantModules(ctx context.Context, tx *sql.Tx) ([]TenantModuleRecord, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, school_id, module_code, is_enabled, enabled_at, enabled_by
		FROM platform.tenant_modules
		ORDER BY module_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TenantModuleRecord
	for rows.Next() {
		var m TenantModuleRecord
		if err := rows.Scan(&m.ID, &m.SchoolID, &m.ModuleCode, &m.IsEnabled, &m.EnabledAt, &m.EnabledBy); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SetModuleEnabled upserts the enablement row for moduleCode. Intended for
// the future Super Admin Platform; unused by any request path yet.
func SetModuleEnabled(ctx context.Context, tx *sql.Tx, schoolID, moduleCode string, isEnabled bool, enabledBy sql.NullString) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO platform.tenant_modules (school_id, module_code, is_enabled, enabled_at, enabled_by)
		VALUES ($1, $2, $3, now(), $4)
		ON CONFLICT (school_id, module_code)
		DO UPDATE SET is_enabled = EXCLUDED.is_enabled, enabled_at = now(), enabled_by = EXCLUDED.enabled_by`,
		schoolID, moduleCode, isEnabled, enabledBy)
	return err
}
