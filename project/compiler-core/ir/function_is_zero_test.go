package ir

import "testing"

func TestFunctionIsZero(t *testing.T) {
	if !(Function{}).IsZero() {
		t.Fatal("expected")
	}
}
