package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/temarilink/core/internal/platform/audit"
	tdb "github.com/temarilink/core/pkg/db"
)

var (
	ErrInvalidCredentials = errors.New("invalid phone or password")
	ErrAccountNotActive   = errors.New("account is not active")
	ErrTokenExpiredOrUsed = errors.New("refresh token expired, revoked, or unknown")
)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64 // seconds, matches the API example in Technical Documentation §8.2
}

// Login validates phone+password within the given school's tenant scope,
// then issues an access/refresh token pair. schoolID comes directly from
// the request body (Technical Documentation §8.2 login example) - the
// client must know which school it's logging into, same as the existing
// RBAC/tenant model everywhere else in this system.
func Login(ctx context.Context, conn *sql.DB, jwtSecret []byte, schoolID, phone, password, ipAddress, userAgent string) (*TokenPair, error) {
	var pair *TokenPair

	err := tdb.WithSchoolContext(ctx, conn, schoolID, func(tx *sql.Tx) error {
		user, err := GetUserByPhone(ctx, tx, phone)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return ErrInvalidCredentials
			}
			return err
		}

		if !VerifyPassword(user.PasswordHash, password) {
			return ErrInvalidCredentials
		}
		if user.Status != "active" {
			return ErrAccountNotActive
		}

		roleCode, permissions, err := GetActiveRoleAndPermissions(ctx, tx, user.ID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				// User exists but has no active role assignment - a
				// configuration error, treated as invalid credentials
				// rather than leaking "this account exists but is
				// misconfigured" to an unauthenticated caller.
				return ErrInvalidCredentials
			}
			return err
		}

		accessToken, err := GenerateAccessToken(jwtSecret, user.ID, user.SchoolID, roleCode, permissions)
		if err != nil {
			return err
		}

		rawRefresh, refreshHash, err := GenerateRefreshToken()
		if err != nil {
			return err
		}

		if err := StoreRefreshToken(ctx, tx, user.ID, user.SchoolID, refreshHash,
			time.Now().Add(RefreshTokenTTL), ipAddress, userAgent); err != nil {
			return err
		}

		if err := TouchLastLogin(ctx, tx, user.ID); err != nil {
			return err
		}

		// Logged inside the same tx as the login itself, per
		// docs/ARCHITECTURE_V4_REPLAN.md §5/§9: audit logging is part of
		// the Definition of Done, and riding on this tx means the audit
		// row commits or rolls back atomically with the login it records
		// (see internal/platform/audit doc.go). Best-effort in the sense
		// that a malformed Entry can't happen here (fields are hardcoded),
		// but a genuine DB error IS propagated - an audit write failing
		// silently would defeat the point of having one.
		if err := audit.Log(ctx, tx, audit.Entry{
			SchoolID:    user.SchoolID,
			ActorUserID: user.ID,
			Action:      "auth.login.success",
			EntityType:  "user",
			EntityID:    user.ID,
			IPAddress:   ipAddress,
			UserAgent:   userAgent,
		}); err != nil {
			return err
		}

		pair = &TokenPair{
			AccessToken:  accessToken,
			RefreshToken: rawRefresh,
			ExpiresIn:    int64(AccessTokenTTL.Seconds()),
		}
		return nil
	})

	if err != nil {
		// The failure path deliberately does NOT touch the transaction
		// above - it already rolled back (WithSchoolContext rolls back on
		// any non-nil error from the closure), which would take any audit
		// row written inside it down with it. Recording the failed attempt
		// itself needs an independent transaction, hence LogStandalone -
		// see internal/platform/audit doc.go. Best-effort: a failure here
		// must never mask the real auth error the caller is waiting for.
		if errors.Is(err, ErrInvalidCredentials) || errors.Is(err, ErrAccountNotActive) {
			_ = audit.LogStandalone(ctx, conn, audit.Entry{
				SchoolID:  schoolID,
				Action:    "auth.login.failed",
				IPAddress: ipAddress,
				UserAgent: userAgent,
			})
		}
		return nil, err
	}
	return pair, nil
}

// Refresh looks up the presented refresh token (no tenant context needed
// yet - see migration 007 and LookupRefreshToken's doc comment), validates
// it, rotates it (old token revoked, new one issued - limits the damage
// window of a leaked refresh token), and issues a new access token.
func Refresh(ctx context.Context, conn *sql.DB, jwtSecret []byte, rawToken, ipAddress, userAgent string) (*TokenPair, error) {
	tokenHash := HashRefreshToken(rawToken)

	record, err := LookupRefreshToken(ctx, conn, tokenHash)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrTokenExpiredOrUsed
		}
		return nil, err
	}
	if record.RevokedAt.Valid || time.Now().After(record.ExpiresAt) {
		return nil, ErrTokenExpiredOrUsed
	}

	var pair *TokenPair
	err = tdb.WithSchoolContext(ctx, conn, record.SchoolID, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `SELECT status FROM iam.users WHERE id = $1`, record.UserID)
		var status string
		if err := row.Scan(&status); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrAccountNotActive
			}
			return err
		}
		if status != "active" {
			return ErrAccountNotActive
		}

		roleCode, permissions, err := GetActiveRoleAndPermissions(ctx, tx, record.UserID)
		if err != nil {
			return err
		}

		accessToken, err := GenerateAccessToken(jwtSecret, record.UserID, record.SchoolID, roleCode, permissions)
		if err != nil {
			return err
		}

		rawRefresh, refreshHash, err := GenerateRefreshToken()
		if err != nil {
			return err
		}
		if err := StoreRefreshToken(ctx, tx, record.UserID, record.SchoolID, refreshHash,
			time.Now().Add(RefreshTokenTTL), ipAddress, userAgent); err != nil {
			return err
		}

		pair = &TokenPair{
			AccessToken:  accessToken,
			RefreshToken: rawRefresh,
			ExpiresIn:    int64(AccessTokenTTL.Seconds()),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Revoke the old token AFTER the new one is successfully committed -
	// never revoke-then-fail-to-issue, which would lock the user out.
	if err := RevokeRefreshToken(ctx, conn, tokenHash); err != nil {
		return nil, err
	}

	return pair, nil
}
