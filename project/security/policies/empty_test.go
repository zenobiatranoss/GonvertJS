package policies

import "testing"

func TestRegistryEmptyMethod(t *testing.T) {
	var r Registry
	if !r.Empty() {
		t.Fatal("expected")
	}
}
