package generics

import "testing"

func TestSubstitutionParam(t *testing.T) {
	s := Substitution{Param: "T"}
	if s.Param != "T" {
		t.Fatalf("%#v", s)
	}
}
