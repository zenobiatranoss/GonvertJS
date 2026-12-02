package specs

import "testing"

func TestRegistryEmptyMethod(t *testing.T) {
	r := NewRegistry()
	if !r.Empty() {
		t.Fatal("expected")
	}
}
