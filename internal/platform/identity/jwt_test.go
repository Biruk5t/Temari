package identity

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndValidateAccessToken(t *testing.T) {
	secret := []byte("test-secret-at-least-32-bytes-long!")

	tokenString, err := GenerateAccessToken(secret, "user-1", "school-1", "teacher", []string{"grades:write:class"})
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	claims, err := ValidateAccessToken(secret, tokenString)
	if err != nil {
		t.Fatalf("ValidateAccessToken returned error for a freshly generated token: %v", err)
	}

	if claims.UserID != "user-1" {
		t.Errorf("UserID = %q, want %q", claims.UserID, "user-1")
	}
	if claims.SchoolID != "school-1" {
		t.Errorf("SchoolID = %q, want %q", claims.SchoolID, "school-1")
	}
	if claims.Role != "teacher" {
		t.Errorf("Role = %q, want %q", claims.Role, "teacher")
	}
	if len(claims.Permissions) != 1 || claims.Permissions[0] != "grades:write:class" {
		t.Errorf("Permissions = %v, want [grades:write:class]", claims.Permissions)
	}
}

func TestValidateAccessToken_WrongSecret(t *testing.T) {
	secret := []byte("test-secret-at-least-32-bytes-long!")
	otherSecret := []byte("a-completely-different-secret-32b!!")

	tokenString, err := GenerateAccessToken(secret, "user-1", "school-1", "teacher", nil)
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	if _, err := ValidateAccessToken(otherSecret, tokenString); err == nil {
		t.Error("expected error validating token signed with a different secret, got nil")
	}
}

func TestValidateAccessToken_Expired(t *testing.T) {
	secret := []byte("test-secret-at-least-32-bytes-long!")

	claims := Claims{
		UserID:   "user-1",
		SchoolID: "school-1",
		Role:     "teacher",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(secret)
	if err != nil {
		t.Fatalf("failed to sign expired test token: %v", err)
	}

	if _, err := ValidateAccessToken(secret, tokenString); err == nil {
		t.Error("expected error validating an expired token, got nil")
	}
}

func TestValidateAccessToken_AlgNoneRejected(t *testing.T) {
	secret := []byte("test-secret-at-least-32-bytes-long!")

	claims := Claims{
		UserID:   "user-1",
		SchoolID: "school-1",
		Role:     "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	tokenString, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to sign alg:none test token: %v", err)
	}

	if _, err := ValidateAccessToken(secret, tokenString); err == nil {
		t.Error("expected ValidateAccessToken to reject an alg:none token, got nil error")
	}
}

func TestGenerateRefreshToken_UniqueAndHashMatches(t *testing.T) {
	raw1, hash1, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken returned error: %v", err)
	}
	raw2, hash2, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken returned error: %v", err)
	}

	if raw1 == raw2 {
		t.Error("two calls to GenerateRefreshToken produced the same raw token")
	}
	if hash1 == hash2 {
		t.Error("two calls to GenerateRefreshToken produced the same hash")
	}
	if HashRefreshToken(raw1) != hash1 {
		t.Error("HashRefreshToken(raw1) does not match the hash returned alongside it")
	}
	if HashRefreshToken(raw2) != hash2 {
		t.Error("HashRefreshToken(raw2) does not match the hash returned alongside it")
	}
}
