package parity

import "testing"

func TestResultHasReason(t *testing.T) {
	if !(Result{Reason: "r"}).HasReason() {
		t.Fatal("expected")
	}
}
