package shims

import "testing"

func TestShimIsZero(t *testing.T) {
	if !(Shim{}).IsZero() {
		t.Fatal("expected")
	}
}
