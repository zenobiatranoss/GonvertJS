package cli

import "testing"

func TestHasCommand(t *testing.T) {
	if !HasCommand([]Command{{Name: "c"}}, "c") {
		t.Fatal("expected")
	}
}
