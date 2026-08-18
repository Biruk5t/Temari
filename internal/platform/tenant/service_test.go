package tenant

import "testing"

// Only isUsableStatus() is unit-testable without a database - same
// limitation as internal/platform/audit, see that package's test file
// comment.

func TestIsUsableStatus(t *testing.T) {
	cases := map[string]bool{
		"active":    true,
		"trial":     true,
		"suspended": false,
		"cancelled": false,
		"":          false,
		"bogus":     false,
	}
	for status, want := range cases {
		if got := isUsableStatus(status); got != want {
			t.Errorf("isUsableStatus(%q) = %v, want %v", status, got, want)
		}
	}
}
