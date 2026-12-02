package decisions

import "testing"

func TestHasStatus(t *testing.T) {
	if !HasStatus([]Record{{Status: StatusAccepted}}, StatusAccepted) {
		t.Fatal("expected")
	}
}
