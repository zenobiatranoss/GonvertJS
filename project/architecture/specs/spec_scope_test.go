package specs

import "testing"

func TestSpecScope(t *testing.T) {
	s := Spec{Scope: "s"}
	if s.Scope != "s" {
		t.Fatalf("%#v", s)
	}
}
