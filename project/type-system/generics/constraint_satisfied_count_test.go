package generics

import "testing"

func TestSatisfiedCount(t *testing.T) {
	if SatisfiedCount([]ConstraintCheck{{Satisfied: true}, {}}) != 1 {
		t.Fatal("bad")
	}
}
