package shims

import "testing"

func TestInventoryPackage(t *testing.T) {
	i := Inventory{Package: "p"}
	if i.Package != "p" {
		t.Fatalf("%#v", i)
	}
}
