package interop

import "testing"

func TestRegistryListEmpty(t *testing.T) {
	var r Registry
	if len(r.List()) != 0 {
		t.Fatal("expected empty")
	}
}
