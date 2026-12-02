package policies

import "testing"

func TestDefaultPolicies(t *testing.T) {
	p := DefaultPolicies()
	if len(p) == 0 {
		t.Fatal("expected policies")
	}
	for _, item := range p {
		if item.Name == "" || item.Description == "" {
			t.Fatalf("invalid policy: %#v", item)
		}
	}
}
