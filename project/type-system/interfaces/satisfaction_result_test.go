package interfaces

import "testing"

func TestSatisfactionResult(t *testing.T) {
	r := SatisfactionResult{Satisfied: false, Missing: []string{"M"}}
	if r.Satisfied || len(r.Missing) != 1 {
		t.Fatalf("%#v", r)
	}
}
