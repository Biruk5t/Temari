package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AccessTokenTTL / RefreshTokenTTL match Technical Documentation §6.1 and
// §12.1 exactly: short-lived access token, longer-lived refresh token
// stored server-side so it can be revoked.
const (
	AccessTokenTTL  = 24 * time.Hour
	RefreshTokenTTL = 7 * 24 * time.Hour
)

// Claims matches the JWT structure documented in Technical Documentation
// §6.1: user_id, school_id, role, permissions, exp.
type Claims struct {
	UserID      string   `json:"user_id"`
	SchoolID    string   `json:"school_id"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}

var ErrInvalidToken = errors.New("invalid or expired token")

func GenerateAccessToken(secret []byte, userID, schoolID, role string, permissions []string) (string, error) {
	claims := Claims{
		UserID:      userID,
		SchoolID:    schoolID,
		Role:        role,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// ValidateAccessToken rejects: expired tokens, tampered signatures, and
// tokens signed with an unexpected algorithm (the classic "alg: none" /
// algorithm-confusion attack - explicitly checked, not just assumed away
// by the library).
func ValidateAccessToken(secret []byte, tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return secret, nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// Refresh tokens are opaque random values, NOT JWTs. Rationale: they carry
// no claims to forge or inspect, they're trivially revocable (delete the
// DB row / set revoked_at), and a leaked hash in the DB is useless without
// the original random value - unlike a JWT secret compromise, which would
// let an attacker forge new tokens.

func GenerateRefreshToken() (raw string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	hash = HashRefreshToken(raw)
	return raw, hash, nil
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
