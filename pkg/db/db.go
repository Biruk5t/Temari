// Package db provides the shared database connection and the tenant-context
// helper every module uses to scope queries to a single school_id.
//
// Technical Documentation §12.3 is explicit: tenant context must be set with
// SET LOCAL (transaction-scoped), never SET (session-scoped), because a
// connection pool can hand the same physical connection to a different
// school's request moments later - a session-scoped setting would leak the
// previous tenant's context into it.
//
// We use set_config('app.current_school_id', $1, true) rather than a raw
// "SET LOCAL ... = $1" string, per the Strategic Implementation Plan's own
// migration note - set_config is a normal function call and safely accepts a
// bound parameter; SET is a utility statement and should never have a value
// interpolated into it by string formatting.
package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func Open(dsn string) (*sql.DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("pinging db: %w", err)
	}
	return conn, nil
}

// WithSchoolContext runs fn inside a transaction with app.current_school_id
// set for that transaction only. Every RLS-protected query a module issues
// must go through this (or an equivalent) - never a bare db.Query on a
// tenant table.
func WithSchoolContext(ctx context.Context, conn *sql.DB, schoolID string, fn func(tx *sql.Tx) error) (err error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `SELECT set_config('app.current_school_id', $1, true)`, schoolID); err != nil {
		return fmt.Errorf("setting tenant context: %w", err)
	}

	if err = fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}
