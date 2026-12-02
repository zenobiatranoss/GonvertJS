package versioning

import "testing"

func TestCompareMinor(t *testing.T) {
	if Compare(Version{1, 1, 0}, Version{1, 2, 0}) != -1 {
		t.Fatal("bad")
	}
}
