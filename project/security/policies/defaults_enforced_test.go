package policies

import "testing"

func TestDefaultsEnforced(t *testing.T) {
	for _, p := range DefaultPolicies() {
		if !p.Enforced {
			t.Fatalf("%#v", p)
		}
	}
}
