package contracts

import "testing"

func TestRegistryCount(t *testing.T) {
	var r Registry
	r.Add(Contract{Name: "a"})
	if r.Count() != 1 {
		t.Fatal(r.Count())
	}
}
