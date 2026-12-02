package interfaces

import "testing"

func TestHasMethod(t *testing.T) {
	s := MethodSet{Methods: []Method{{Name: "M"}}}
	if !s.HasMethod("M") {
		t.Fatal("expected")
	}
}
