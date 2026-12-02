package versioning

import "testing"

func TestLess(t *testing.T) {
	if !(Version{1, 0, 0}).Less(Version{2, 0, 0}) {
		t.Fatal("expected less")
	}
}
