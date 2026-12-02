package versioning

import "testing"

func TestEqual(t *testing.T) {
	if !(Version{1, 0, 0}).Equal(Version{1, 0, 0}) {
		t.Fatal("expected")
	}
}
