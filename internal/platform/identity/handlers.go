package identity

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/temarilink/core/pkg/apiresponse"
)

type loginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
	SchoolID string `json:"school_id"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// LoginHandler matches the request/response shape in Technical
// Documentation §8.2's login example exactly (phone/password/school_id in,
// access_token/refresh_token/expires_in out) - this endpoint is public,
// not behind AuthMiddleware/TenantMiddleware (it's how a client GETS a
// token in the first place).
func LoginHandler(conn *sql.DB, jwtSecret []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			apiresponse.WriteError(w, apiresponse.CodeValidationError, "malformed request body")
			return
		}
		if req.Phone == "" || req.Password == "" || req.SchoolID == "" {
			apiresponse.WriteError(w, apiresponse.CodeValidationError, "phone, password, and school_id are required")
			return
		}

		pair, err := Login(r.Context(), conn, jwtSecret, req.SchoolID, req.Phone, req.Password,
			clientIP(r), r.UserAgent())
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrAccountNotActive):
				// Deliberately the SAME error code/message for both cases -
				// distinguishing "wrong password" from "account suspended"
				// to an unauthenticated caller leaks account status.
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "invalid phone or password")
			default:
				apiresponse.WriteError(w, apiresponse.CodeInternalError, "login failed")
			}
			return
		}

		apiresponse.WriteData(w, http.StatusOK, tokenResponse{
			AccessToken:  pair.AccessToken,
			RefreshToken: pair.RefreshToken,
			ExpiresIn:    pair.ExpiresIn,
		})
	}
}

func RefreshHandler(conn *sql.DB, jwtSecret []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req refreshRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
			apiresponse.WriteError(w, apiresponse.CodeValidationError, "refresh_token is required")
			return
		}

		pair, err := Refresh(r.Context(), conn, jwtSecret, req.RefreshToken, clientIP(r), r.UserAgent())
		if err != nil {
			switch {
			case errors.Is(err, ErrTokenExpiredOrUsed), errors.Is(err, ErrAccountNotActive):
				apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "refresh token invalid, expired, or revoked")
			default:
				apiresponse.WriteError(w, apiresponse.CodeInternalError, "refresh failed")
			}
			return
		}

		apiresponse.WriteData(w, http.StatusOK, tokenResponse{
			AccessToken:  pair.AccessToken,
			RefreshToken: pair.RefreshToken,
			ExpiresIn:    pair.ExpiresIn,
		})
	}
}

// WhoAmIHandler is a deliberately minimal PROTECTED endpoint whose only
// purpose is proving the full chain works: AuthMiddleware parsed the JWT,
// TenantMiddleware opened a tenant-scoped tx and can run an RLS-protected
// query inside it, and the query returns exactly what the token claims -
// nothing from another tenant. Not part of the documented API surface;
// remove or repurpose once Phase 3+ adds real protected endpoints.
func WhoAmIHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := GetClaims(r.Context())
		if !ok {
			apiresponse.WriteError(w, apiresponse.CodeUnauthenticated, "no claims in context")
			return
		}
		tx, ok := GetTx(r.Context())
		if !ok {
			apiresponse.WriteError(w, apiresponse.CodeInternalError, "no tenant-scoped transaction in context")
			return
		}

		var visibleUserCount int
		if err := tx.QueryRowContext(r.Context(), `SELECT count(*) FROM iam.users`).Scan(&visibleUserCount); err != nil {
			apiresponse.WriteError(w, apiresponse.CodeInternalError, "query failed")
			return
		}

		apiresponse.WriteData(w, http.StatusOK, map[string]interface{}{
			"user_id":                claims.UserID,
			"school_id":              claims.SchoolID,
			"role":                   claims.Role,
			"permissions":            claims.Permissions,
			"users_visible_in_school": visibleUserCount, // proves RLS scoping, not just claim parsing
		})
	}
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return fwd
	}
	return r.RemoteAddr
}
