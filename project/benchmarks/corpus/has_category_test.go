package corpus

import "testing"

func TestHasCategory(t *testing.T) {
	if !HasCategory([]Case{{Category: "c"}}, "c") {
		t.Fatal("expected")
	}
}
