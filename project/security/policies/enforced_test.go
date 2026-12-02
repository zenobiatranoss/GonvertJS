package policies

import "testing"

func TestRegistryEnforced(t *testing.T) {
	var r Registry
	r.Add(Policy{Enforced: true})
	r.Add(Policy{Enforced: false})
	if len(r.Enforced()) != 1 {
		t.Fatal(r.Enforced())
	}
}
