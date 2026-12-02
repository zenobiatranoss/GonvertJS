package interfaces

import "testing"

func TestSatisfactionSatisfied(t *testing.T) {
	r := SatisfactionResult{Satisfied: true}
	if !r.Satisfied {
		t.Fatalf("%#v", r)
	}
}
