package packages

import "testing"

func TestHashPackages(t *testing.T) {
	if len(HashPackages()) == 0 {
		t.Fatal("empty")
	}
}
