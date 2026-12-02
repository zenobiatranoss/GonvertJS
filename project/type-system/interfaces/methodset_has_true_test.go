package interfaces

import "testing"

func TestMethodSetHasTrue(t *testing.T) {
	s := MethodSet{Methods: []Method{{Name: "X"}}}
	if !s.Has("X") {
		t.Fatal("expected true")
	}
}
