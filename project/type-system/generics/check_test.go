package generics

import "testing"

func TestConstraintCheck(t *testing.T) {
	c := ConstraintCheck{Param: "T", Arg: "int", Satisfied: true}
	if !c.Satisfied {
		t.Fatalf("%#v", c)
	}
}
