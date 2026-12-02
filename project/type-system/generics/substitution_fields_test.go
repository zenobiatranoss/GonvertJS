package generics

import "testing"

func TestSubstitutionFields(t *testing.T) {
	s := Substitution{Param: "T", Arg: "int"}
	if s.Arg != "int" {
		t.Fatalf("%#v", s)
	}
}
