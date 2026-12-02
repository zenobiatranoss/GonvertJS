package interfaces

import "testing"

func TestImplementation(t *testing.T) {
	i := Implementation{Concrete: "T", Interface: "I", Result: SatisfactionResult{Satisfied: true}}
	if !i.Result.Satisfied {
		t.Fatalf("%#v", i)
	}
}
