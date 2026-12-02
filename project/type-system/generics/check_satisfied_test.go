package generics

import "testing"

func TestConstraintCheckSatisfied(t *testing.T) {
	c := ConstraintCheck{Satisfied: true}
	if !c.Satisfied {
		t.Fatalf("%#v", c)
	}
}
