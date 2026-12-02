package ir

import "testing"

func TestFunctionHasName(t *testing.T) {
	if !(Function{Name: "f"}).HasName() {
		t.Fatal("expected")
	}
}
