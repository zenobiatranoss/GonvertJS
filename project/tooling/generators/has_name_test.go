package generators

import "testing"

func TestHasName(t *testing.T) {
	if !HasName([]Contract{{Name: "a"}}, "a") {
		t.Fatal("expected")
	}
}
