package interop

import "testing"

func TestLookupByPackage(t *testing.T) {
	var r Registry
	r.Add(Binding{Package: "p", Name: "A"})
	r.Add(Binding{Package: "q", Name: "B"})
	if len(r.LookupByPackage("p")) != 1 {
		t.Fatal("expected 1")
	}
}
