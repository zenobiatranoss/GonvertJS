package reference

import "testing"

func TestHasPath(t *testing.T) {
	if !HasPath([]Entry{{Path: "p"}}, "p") {
		t.Fatal("expected")
	}
}
