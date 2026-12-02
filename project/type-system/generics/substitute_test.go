package generics

import "testing"

func TestSubstitution(t *testing.T) {
	s := Substitution{Param: "T", Arg: "int"}
	if s.Param != "T" || s.Arg != "int" {
		t.Fatalf("unexpected: %#v", s)
	}
}
