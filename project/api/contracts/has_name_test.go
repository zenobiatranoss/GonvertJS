package contracts

import "testing"

func TestRegistryHasName(t *testing.T) {
	var r Registry
	r.Add(Contract{Name: "a"})
	if !r.HasName("a") || r.HasName("b") {
		t.Fatal("bad")
	}
}
