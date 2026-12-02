package versioning

import "testing"

func TestIsZero(t *testing.T) {
	if !(Version{}).IsZero() {
		t.Fatal("zero")
	}
	if (Version{Major: 1}).IsZero() {
		t.Fatal("nonzero")
	}
}
