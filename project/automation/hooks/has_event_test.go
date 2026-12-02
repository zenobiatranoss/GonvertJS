package hooks

import "testing"

func TestHasEvent(t *testing.T) {
	if !HasEvent([]Hook{{Event: "e"}}, "e") {
		t.Fatal("expected")
	}
}
