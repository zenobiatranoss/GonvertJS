package policies

import "testing"

func TestRegistry(t *testing.T) {
	var r Registry
	r.Add(Policy{Name: "p"})
	if len(r.List()) != 1 {
		t.Fatal("expected")
	}
}
