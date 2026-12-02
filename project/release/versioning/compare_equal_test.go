package versioning

import "testing"

func TestCompareEqual(t *testing.T) {
	if Compare(Version{1, 1, 1}, Version{1, 1, 1}) != 0 {
		t.Fatal("expected 0")
	}
}
