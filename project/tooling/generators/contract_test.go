package generators

import "testing"

func TestContract(t *testing.T) {
	c := Contract{Name: "g", Input: "in", Output: "out", Deterministic: true}
	if !c.Deterministic {
		t.Fatalf("unexpected: %#v", c)
	}
}
