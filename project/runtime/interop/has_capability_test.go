package interop

import "testing"

func TestHasCapability(t *testing.T) {
	if !HasCapability([]Capability{{Name: "c"}}, "c") {
		t.Fatal("expected")
	}
}
