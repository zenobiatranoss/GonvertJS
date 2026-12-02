package parity

import "testing"

func TestResultIsPassed(t *testing.T) {
	if !(Result{Passed: true}).IsPassed() {
		t.Fatal("expected")
	}
}
