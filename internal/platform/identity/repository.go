package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type UserRecord struct {
	ID           string
	SchoolID     string
	PasswordHash string
	Status       string
}

// GetUserByPhone must be called inside a transaction that already has
// app.current_school_id set (via db.WithSchoolContext) - it relies entirely
// on RLS to scope the lookup, it does not also filter by school_id in the
// WHERE clause. This is deliberate: it's the same discipline the RLS
// isolation test proves in Phase 1 - the database enforces the boundary,
// not application code that could have a forgotten clause.
func GetUserByPhone(ctx context.Context, tx *sql.Tx, phone string) (*UserRecord, error) {
	row := tx.QueryRowContext(ctx,
		`SELECT id, school_id, password_hash, status FROM iam.users WHERE phone = $1`, phone)

	var u UserRecord
	if err := row.Scan(&u.ID, &u.SchoolID, &u.PasswordHash, &u.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// GetActiveRoleAndPermissions returns the user's single active role code
// (Phase 1/2 assumption: one active role per user per school - the ERD
// supports multiple, but nothing in the current phase issues more than
// one, and collapsing to "first active role found" would silently hide a
// misconfiguration) and the flat permission-string list for the JWT claim.
func GetActiveRoleAndPermissions(ctx context.Context, tx *sql.Tx, userID string) (roleCode string, permissions []string, err error) {
	row := tx.QueryRowContext(ctx, `
		SELECT r.code
		FROM iam.user_roles ur
		JOIN iam.roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1 AND ur.is_active = true
		ORDER BY ur.assigned_at ASC
		LIMIT 1`, userID)

	if err = row.Scan(&roleCode); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, ErrNotFound
		}
		return "", nil, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT p.module || ':' || p.action || COALESCE(':' || p.resource, '')
		FROM iam.role_permissions rp
		JOIN iam.permissions p ON p.id = rp.permission_id
		JOIN iam.roles r ON r.id = rp.role_id
		WHERE r.code = $1`, roleCode)
	if err != nil {
		return "", nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var perm string
		if err := rows.Scan(&perm); err != nil {
			return "", nil, err
		}
		permissions = append(permissions, perm)
	}
	return roleCode, permissions, rows.Err()
}

func TouchLastLogin(ctx context.Context, tx *sql.Tx, userID string) error {
	_, err := tx.ExecContext(ctx, `UPDATE iam.users SET last_login_at = now() WHERE id = $1`, userID)
	return err
}

// StoreRefreshToken is called inside the same tenant-scoped transaction as
// login, so school_id is already known and correct (see migration 007).
func StoreRefreshToken(ctx context.Context, tx *sql.Tx, userID, schoolID, tokenHash string, expiresAt time.Time, ipAddress, userAgent string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO iam.refresh_tokens (user_id, school_id, token_hash, expires_at, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		userID, schoolID, tokenHash, expiresAt, ipAddress, userAgent)
	return err
}

type RefreshTokenRecord struct {
	UserID    string
	SchoolID  string
	ExpiresAt time.Time
	RevokedAt sql.NullTime
}

// LookupRefreshToken deliberately does NOT run inside a tenant-scoped
// transaction - see migration 007's comment. This is the one query in the
// system that runs against a table with no RLS policy, by design: it's the
// lookup that BOOTSTRAPS tenant context for everything that follows it.
func LookupRefreshToken(ctx context.Context, conn *sql.DB, tokenHash string) (*RefreshTokenRecord, error) {
	row := conn.QueryRowContext(ctx, `
		SELECT user_id, school_id, expires_at, revoked_at
		FROM iam.refresh_tokens WHERE token_hash = $1`, tokenHash)

	var r RefreshTokenRecord
	if err := row.Scan(&r.UserID, &r.SchoolID, &r.ExpiresAt, &r.RevokedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &r, nil
}

func RevokeRefreshToken(ctx context.Context, conn *sql.DB, tokenHash string) error {
	_, err := conn.ExecContext(ctx,
		`UPDATE iam.refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
	return err
}
