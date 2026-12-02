package coverage

import "testing"

func TestHasName(t *testing.T) {
	if !HasName([]Report{{Name: "n"}}, "n") {
		t.Fatal("expected")
	}
}
