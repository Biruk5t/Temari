package identity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

var testSecret = []byte("test-secret-at-least-32-bytes-long!")

func okHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
}

func TestAuthMiddleware_MissingBearerToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/whoami", nil)
	rec := httptest.NewRecorder()

	AuthMiddleware(testSecret)(okHandler()).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/whoami", nil)
	req.Header.Set("Authorization", "Bearer not-a-valid-jwt")
	rec := httptest.NewRecorder()

	AuthMiddleware(testSecret)(okHandler()).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthMiddleware_MissingSchoolID(t *testing.T) {
	// A token with no school_id claim must be rejected outright, per the
	// "belt-and-suspenders" comment in AuthMiddleware.
	tokenString, err := GenerateAccessToken(testSecret, "user-1", "", "admin", nil)
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/whoami", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()

	AuthMiddleware(testSecret)(okHandler()).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthMiddleware_ValidToken_PassesClaimsThrough(t *testing.T) {
	tokenString, err := GenerateAccessToken(testSecret, "user-1", "school-1", "admin", []string{"users:write"})
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	var gotClaims *Claims
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotClaims, _ = GetClaims(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/whoami", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()

	AuthMiddleware(testSecret)(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotClaims == nil {
		t.Fatal("expected claims to be present in the downstream request context")
	}
	if gotClaims.UserID != "user-1" || gotClaims.SchoolID != "school-1" {
		t.Errorf("claims = %+v, want user-1/school-1", gotClaims)
	}
}

func TestRequirePermission_Granted(t *testing.T) {
	claims := &Claims{UserID: "user-1", SchoolID: "school-1", Permissions: []string{"grades:write:class"}}
	req := httptest.NewRequest(http.MethodPost, "/grades", nil)
	req = req.WithContext(contextWithClaims(req, claims))
	rec := httptest.NewRecorder()

	RequirePermission("grades:write:class")(okHandler()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRequirePermission_Denied(t *testing.T) {
	claims := &Claims{UserID: "user-1", SchoolID: "school-1", Permissions: []string{"grades:read:class"}}
	req := httptest.NewRequest(http.MethodPost, "/grades", nil)
	req = req.WithContext(contextWithClaims(req, claims))
	rec := httptest.NewRecorder()

	RequirePermission("grades:write:class")(okHandler()).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestRequirePermission_NoClaims(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/grades", nil)
	rec := httptest.NewRecorder()

	RequirePermission("grades:write:class")(okHandler()).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// contextWithClaims is a small test helper mirroring what AuthMiddleware
// does, so RequirePermission can be tested in isolation without minting a
// real JWT.
func contextWithClaims(r *http.Request, claims *Claims) context.Context {
	return context.WithValue(r.Context(), claimsCtxKey, claims)
}
