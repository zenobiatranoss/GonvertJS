package ir

import "testing"

func TestFunctionIsEmpty(t *testing.T) {
	if !(Function{}).IsEmpty() {
		t.Fatal("expected")
	}
}
