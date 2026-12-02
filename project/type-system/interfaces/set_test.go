package interfaces

import "testing"

func TestMethodSetEmpty(t *testing.T) {
	var s MethodSet
	if s.Has("x") {
		t.Fatal("unexpected")
	}
}
