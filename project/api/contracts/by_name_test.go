package contracts

import "testing"

func TestRegistryByName(t *testing.T) {
	var r Registry
	r.Add(Contract{Name: "a"})
	c, ok := r.ByName("a")
	if !ok || c.Name != "a" {
		t.Fatalf("%#v %v", c, ok)
	}
}
