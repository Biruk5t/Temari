package tenant

import (
	"context"
	"database/sql"
	"errors"
)

// usableStatuses are subscription statuses that count as "the school can
// use the platform". Pulled out as its own pure function (rather than
// inlined into IsSubscriptionActive) so the policy is unit-testable without
// a database - see service_test.go.
func isUsableStatus(status string) bool {
	return status == "active" || status == "trial"
}

// IsSubscriptionActive reports whether the tenant scoped by tx currently
// has a usable subscription. Must be called inside a transaction with
// app.current_school_id already set (see GetCurrentSubscription) - it takes
// no schoolID parameter of its own precisely because it relies entirely on
// that RLS scoping, not a value the caller passes in.
//
// Default-open: a school with no subscription row at all is treated as
// active. See doc.go for why - Super Admin Platform, the thing that would
// create these rows, does not exist yet.
func IsSubscriptionActive(ctx context.Context, tx *sql.Tx) (bool, error) {
	sub, err := GetCurrentSubscription(ctx, tx)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return true, nil
		}
		return false, err
	}
	return isUsableStatus(sub.Status), nil
}

// IsModuleEnabled reports whether moduleCode is enabled for the tenant
// scoped by tx. Must be called inside a transaction with
// app.current_school_id already set (see GetTenantModule) - same
// RLS-only-scoping reasoning as IsSubscriptionActive.
//
// Default-open, same rationale as IsSubscriptionActive: a school with no
// explicit enablement row for moduleCode is treated as enabled.
func IsModuleEnabled(ctx context.Context, tx *sql.Tx, moduleCode string) (bool, error) {
	m, err := GetTenantModule(ctx, tx, moduleCode)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return true, nil
		}
		return false, err
	}
	return m.IsEnabled, nil
}
