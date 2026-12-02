package policies

import "testing"

func TestRegistryHasName(t *testing.T) {
	var r Registry
	r.Add(Policy{Name: "p"})
	if !r.HasName("p") {
		t.Fatal("expected")
	}
}
