package public

import "testing"

func TestVersionCompare(t *testing.T) {
	if (Version{Major: 1, Minor: 0, Patch: 0}).Compare(Version{Major: 1, Minor: 0, Patch: 1}) != -1 {
		t.Fatal("bad")
	}
}
