package shims

import "testing"

func TestInventoryMissing(t *testing.T) {
	inv := Inventory{Package: "fmt", Required: []string{"Println", "Printf"}, Provided: []string{"Println"}}
	missing := inv.Missing()
	if len(missing) != 1 || missing[0] != "Printf" {
		t.Fatalf("unexpected missing: %#v", missing)
	}
}
