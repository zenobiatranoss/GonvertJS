package packages

import "testing"

func TestRuntimePackages(t *testing.T) {
	if len(RuntimePackages()) == 0 {
		t.Fatal("empty")
	}
}
