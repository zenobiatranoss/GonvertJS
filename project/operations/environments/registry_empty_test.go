package environments

import "testing"

func TestRegistryEmpty(t *testing.T) {
	var r Registry
	if len(r.List()) != 0 {
		t.Fatal("expected empty")
	}
}
