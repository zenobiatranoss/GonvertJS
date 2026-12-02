package policies

import "testing"

func TestRegistryCount(t *testing.T) {
	var r Registry
	r.Add(Policy{})
	if r.Count() != 1 {
		t.Fatal(r.Count())
	}
}
