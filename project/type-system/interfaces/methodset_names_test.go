package interfaces

import "testing"

func TestMethodSetNames(t *testing.T) {
	s := MethodSet{Methods: []Method{{Name: "A"}, {Name: "B"}}}
	names := s.Names()
	if len(names) != 2 || names[0] != "A" {
		t.Fatalf("%#v", names)
	}
}
