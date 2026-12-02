package shims

import "testing"

func TestShimHasFile(t *testing.T) {
	if !(Shim{File: "f.js"}).HasFile() {
		t.Fatal("expected")
	}
}
