package interfaces

import "testing"

func TestMethodSetHasFalse(t *testing.T) {
	var s MethodSet
	if s.Has("No") {
		t.Fatal("unexpected")
	}
}
