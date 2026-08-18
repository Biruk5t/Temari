package audit

import (
	"context"
	"database/sql"
	"encoding/json"
)

// Entry is one audit event. SchoolID and Action are required; everything
// else is optional depending on what kind of event this is (see doc.go).
type Entry struct {
	SchoolID    string
	ActorUserID string // empty when the actor isn't known/authenticated yet (e.g. a failed login)
	Action      string // e.g. "auth.login.success", "auth.login.failed"
	EntityType  string
	EntityID    string
	Before      interface{} // marshaled to JSONB before_state; nil for non-mutation events
	After       interface{} // marshaled to JSONB after_state; nil for non-mutation events
	IPAddress   string
	UserAgent   string
}

// insert writes e inside tx. It does not commit - the caller's transaction
// (or LogStandalone's own transaction) controls that, per the atomicity
// guarantee the audit log is supposed to provide.
//
// Optional fields are converted from Go's zero value ("") to a real nil
// BEFORE binding, rather than doing it in SQL with e.g. NULLIF($n, '') -
// actor_user_id is a UUID column, and NULLIF($n, '') left for Postgres to
// type-infer inside a plain INSERT ... VALUES is the kind of thing that
// only reliably works with an explicit ::UUID cast (see the RLS policies'
// own NULLIF(...)::UUID pattern in the migrations). Converting to nil in Go
// sidesteps that entirely and matches how this codebase already handles
// optional columns elsewhere (sql.NullString/sql.NullTime, e.g.
// RevokedAt in internal/platform/identity/repository.go).
func insert(ctx context.Context, tx *sql.Tx, e Entry) error {
	beforeJSON, err := marshalNullable(e.Before)
	if err != nil {
		return err
	}
	afterJSON, err := marshalNullable(e.After)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO platform.audit_log
			(school_id, actor_user_id, action, entity_type, entity_id, before_state, after_state, ip_address, user_agent)
		VALUES
			($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		e.SchoolID, nullableString(e.ActorUserID), e.Action, nullableString(e.EntityType), nullableString(e.EntityID),
		beforeJSON, afterJSON, nullableString(e.IPAddress), nullableString(e.UserAgent))
	return err
}

// nullableString returns nil for an empty string (so the driver binds SQL
// NULL) and the string itself otherwise.
func nullableString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// marshalNullable returns nil (not the string "null") for a nil input, so
// the column stays SQL NULL rather than becoming the JSON literal null -
// matches before_state/after_state being nullable by design (doc.go: "only
// meaningful for mutations").
//
// Returns string, not []byte: lib/pq binds a []byte parameter as bytea, and
// a jsonb column has no implicit bytea->jsonb cast (it would error). A
// string parameter binds as text (unknown/inferred type), which Postgres
// CAN implicitly cast to jsonb on assignment - same reasoning as
// nullableString below, just for a different underlying driver behavior.
func marshalNullable(v interface{}) (interface{}, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}
