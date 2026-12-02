package policies

import "testing"

func TestPolicy(t *testing.T) {
	p := Policy{Name: "n", Description: "d", Enforced: true}
	if !p.Enforced {
		t.Fatalf("%#v", p)
	}
}
