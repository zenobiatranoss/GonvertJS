package diagrams

import "testing"

func TestHasFormat(t *testing.T) {
	if !HasFormat([]Diagram{{Format: "svg"}}, "svg") {
		t.Fatal("expected")
	}
}
