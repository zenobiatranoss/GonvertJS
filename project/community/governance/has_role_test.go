package governance

import "testing"

func TestHasRole(t *testing.T) {
	if !HasRole([]Role{{Name: "r"}}, "r") {
		t.Fatal("expected")
	}
}
