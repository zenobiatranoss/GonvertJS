package generics

import "testing"

func TestConstraintCheckParam(t *testing.T) {
	c := ConstraintCheck{Param: "T"}
	if c.Param != "T" {
		t.Fatalf("%#v", c)
	}
}
