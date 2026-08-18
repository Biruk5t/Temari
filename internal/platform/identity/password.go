package identity

import "golang.org/x/crypto/bcrypt"

// bcryptCost 12 is a deliberate choice: default (10) is fast enough that
// offline brute-force of a leaked hash is cheaper than it should be for a
// financial-adjacent system; 12 costs ~250ms/hash on modest hardware,
// negligible for a login request, meaningfully harder to brute-force.
const bcryptCost = 12

func HashPassword(plaintext string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword returns true if plaintext matches the stored hash. Never
// returns an error for a mismatch (that would leak timing/error-shape
// information); only returns an error for a malformed hash, which should
// never happen against our own DB.
func VerifyPassword(hash, plaintext string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext))
	return err == nil
}
