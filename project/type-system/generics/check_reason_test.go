package generics

import "testing"

func TestConstraintCheckReason(t *testing.T) {
	c := ConstraintCheck{Reason: "r"}
	if c.Reason != "r" {
		t.Fatalf("%#v", c)
	}
}
