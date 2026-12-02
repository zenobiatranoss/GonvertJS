package diagrams

import "testing"

func TestHasName(t *testing.T) {
	if !HasName([]Diagram{{Name: "d"}}, "d") {
		t.Fatal("expected")
	}
}
