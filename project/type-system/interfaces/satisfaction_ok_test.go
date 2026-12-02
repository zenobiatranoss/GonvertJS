package interfaces

import "testing"

func TestSatisfactionOK(t *testing.T) {
	r := SatisfactionResult{Satisfied: true}
	if !r.Satisfied {
		t.Fatalf("%#v", r)
	}
}
