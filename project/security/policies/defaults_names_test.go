package policies

import "testing"

func TestDefaultsNames(t *testing.T) {
	for _, p := range DefaultPolicies() {
		if p.Name == "" {
			t.Fatalf("%#v", p)
		}
	}
}
