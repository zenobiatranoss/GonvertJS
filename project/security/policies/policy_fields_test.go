package policies

import "testing"

func TestPolicyFields(t *testing.T) {
	p := Policy{Name: "n", Description: "d", Enforced: false}
	if p.Enforced {
		t.Fatalf("%#v", p)
	}
}
