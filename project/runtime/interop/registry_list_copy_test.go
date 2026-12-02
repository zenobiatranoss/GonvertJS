package interop

import "testing"

func TestRegistryListCopy(t *testing.T) {
	var r Registry
	r.Add(Binding{Name: "a"})
	l := r.List()
	l[0].Name = "b"
	if r.List()[0].Name != "a" {
		t.Fatal("list should be copy")
	}
}
