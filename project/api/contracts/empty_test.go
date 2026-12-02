package contracts

import "testing"

func TestRegistryEmpty(t *testing.T) {
	var r Registry
	if !r.Empty() {
		t.Fatal("expected")
	}
}
