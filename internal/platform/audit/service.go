package audit

import (
	"context"
	"database/sql"
	"errors"

	tdb "github.com/temarilink/core/pkg/db"
)

var (
	ErrMissingSchoolID = errors.New("audit entry requires a school id")
	ErrMissingAction   = errors.New("audit entry requires an action")
)

// validate is pulled out on its own (rather than inlined in Log) so it can
// be unit-tested without a database - see service_test.go.
func validate(e Entry) error {
	if e.SchoolID == "" {
		return ErrMissingSchoolID
	}
	if e.Action == "" {
		return ErrMissingAction
	}
	return nil
}

// Log records e inside the caller's existing tenant-scoped transaction, so
// it commits or rolls back atomically with whatever it's recording. This is
// the preferred entry point - use it whenever a tx is already in hand (e.g.
// via identity.GetTx inside a request already behind
// identity.TenantMiddleware).
func Log(ctx context.Context, tx *sql.Tx, e Entry) error {
	if err := validate(e); err != nil {
		return err
	}
	return insert(ctx, tx, e)
}

// LogStandalone opens its own short-lived tenant-scoped transaction for e.
// Use this only when the event must survive independently of a transaction
// that is about to roll back (the canonical example: a failed login attempt
// - the Login transaction rolls back on ErrInvalidCredentials, but the
// audit trail of the failed attempt itself must not disappear with it).
//
// Deliberately best-effort by convention: callers should treat a
// LogStandalone failure as loggable-but-non-fatal and never let it replace
// or mask the original error they were already about to return. It does not
// swallow its own error - the caller decides how much to care.
func LogStandalone(ctx context.Context, conn *sql.DB, e Entry) error {
	if err := validate(e); err != nil {
		return err
	}
	return tdb.WithSchoolContext(ctx, conn, e.SchoolID, func(tx *sql.Tx) error {
		return insert(ctx, tx, e)
	})
}
