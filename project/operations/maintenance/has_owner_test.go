package maintenance

import "testing"

func TestHasOwner(t *testing.T) {
	if !HasOwner([]Task{{Owner: "o"}}, "o") {
		t.Fatal("expected")
	}
}
