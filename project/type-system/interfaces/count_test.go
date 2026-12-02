package interfaces

import "testing"

func TestMethodSetCount(t *testing.T) {
	s := MethodSet{Methods: []Method{{Name: "A"}}}
	if s.Count() != 1 {
		t.Fatal(s.Count())
	}
}
