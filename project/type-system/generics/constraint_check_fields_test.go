package generics

import "testing"

func TestConstraintCheckFields(t *testing.T) {
	c := ConstraintCheck{Param: "T", Arg: "int", Satisfied: false, Reason: "r"}
	if c.Satisfied {
		t.Fatalf("%#v", c)
	}
}
