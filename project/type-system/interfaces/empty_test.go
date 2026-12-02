package interfaces

import "testing"

func TestMethodSetEmptyMethod(t *testing.T) {
	var s MethodSet
	if !s.Empty() {
		t.Fatal("expected empty")
	}
}
