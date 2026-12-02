package tutorials

import "testing"

func TestHasLevel(t *testing.T) {
	if !HasLevel([]Tutorial{{Level: "beginner"}}, "beginner") {
		t.Fatal("expected")
	}
}
