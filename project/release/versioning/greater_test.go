package versioning

import "testing"

func TestGreater(t *testing.T) {
	if !(Version{2, 0, 0}).Greater(Version{1, 0, 0}) {
		t.Fatal("expected greater")
	}
}
