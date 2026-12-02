package policies

import "testing"

func TestPolicyEnforcedFalse(t *testing.T) {
	p := Policy{Enforced: false}
	if p.Enforced {
		t.Fatalf("%#v", p)
	}
}
