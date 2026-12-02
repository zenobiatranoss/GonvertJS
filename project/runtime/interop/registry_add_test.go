package interop

import "testing"

func TestRegistryAdd(t *testing.T) {
	var r Registry
	r.Add(Binding{Package: "p"})
	if len(r.List()) != 1 {
		t.Fatal("expected 1")
	}
}
