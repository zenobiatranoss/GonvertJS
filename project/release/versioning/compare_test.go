package versioning

import "testing"

func TestCompare(t *testing.T) {
	if Compare(Version{1, 0, 0}, Version{1, 0, 1}) != -1 {
		t.Fatal("bad")
	}
	if Compare(Version{2, 0, 0}, Version{1, 9, 9}) != 1 {
		t.Fatal("bad")
	}
	if Compare(Version{1, 2, 3}, Version{1, 2, 3}) != 0 {
		t.Fatal("bad")
	}
}
