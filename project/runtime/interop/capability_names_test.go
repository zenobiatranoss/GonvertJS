package interop

import "testing"

func TestCapabilityNames(t *testing.T) {
	if CapabilityNames([]Capability{{Name: "c"}})[0] != "c" {
		t.Fatal("bad")
	}
}
