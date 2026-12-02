package audits

import "testing"

func TestHasID(t *testing.T) {
	if !HasID([]Audit{{ID: "A"}}, "A") {
		t.Fatal("expected")
	}
}
