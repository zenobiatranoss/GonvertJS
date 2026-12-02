package shims

import "testing"

func TestHasPackage(t *testing.T) {
	if !HasPackage([]Shim{{Package: "p"}}, "p") {
		t.Fatal("expected")
	}
}
