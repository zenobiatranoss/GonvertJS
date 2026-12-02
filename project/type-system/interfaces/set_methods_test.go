package interfaces

import "testing"

func TestMethodSetMethods(t *testing.T) {
	s := MethodSet{Methods: []Method{{Name: "A"}}}
	if len(s.Methods) != 1 {
		t.Fatalf("%#v", s)
	}
}
