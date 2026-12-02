package policies

import "testing"

func TestPolicyEnforced(t *testing.T) {
	p := Policy{Enforced: true}
	if !p.Enforced {
		t.Fatalf("%#v", p)
	}
}
