package identity

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	if !VerifyPassword(hash, "correct-horse-battery-staple") {
		t.Error("VerifyPassword returned false for the correct plaintext")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Error("VerifyPassword returned true for an incorrect plaintext")
	}
}

func TestHashPassword_ProducesDifferentHashesForSamePlaintext(t *testing.T) {
	// bcrypt salts each hash, so two hashes of the same plaintext must differ.
	hash1, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	hash2, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	if hash1 == hash2 {
		t.Error("HashPassword produced identical hashes for the same plaintext on two calls (missing salt?)")
	}
	if !VerifyPassword(hash1, "same-password") || !VerifyPassword(hash2, "same-password") {
		t.Error("both hashes should verify against the original plaintext")
	}
}

func TestVerifyPassword_MalformedHash(t *testing.T) {
	if VerifyPassword("not-a-real-bcrypt-hash", "anything") {
		t.Error("VerifyPassword returned true against a malformed hash")
	}
}
