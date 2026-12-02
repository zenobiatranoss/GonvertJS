package advanced

import "testing"

func TestHasName(t *testing.T) {
	if !HasName([]Example{{Name: "e"}}, "e") {
		t.Fatal("expected")
	}
}
