package profiles

import "testing"

func TestHasFormat(t *testing.T) {
	if !HasFormat([]Profile{{Format: "json"}}, "json") {
		t.Fatal("expected")
	}
}
