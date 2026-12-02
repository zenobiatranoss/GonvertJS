package contracts

import "testing"

func TestRegistryEmpty2(t *testing.T) {
	var r Registry
	if len(r.List()) != 0 {
		t.Fatal("expected empty")
	}
}
