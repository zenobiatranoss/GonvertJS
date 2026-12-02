package versioning

import "testing"

func TestIsStable(t *testing.T) {
	if !(Version{Major: 1}).IsStable() {
		t.Fatal("expected")
	}
}
