package scripts

import "testing"

func TestByName(t *testing.T) {
	s, ok := ByName([]Script{{Name: "a"}}, "a")
	if !ok || s.Name != "a" {
		t.Fatalf("%#v %v", s, ok)
	}
}
