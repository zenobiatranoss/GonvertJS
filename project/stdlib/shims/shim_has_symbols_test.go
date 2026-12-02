package shims

import "testing"

func TestShimHasSymbols(t *testing.T) {
	if !(Shim{Symbols: []string{"f"}}).HasSymbols() {
		t.Fatal("expected")
	}
}
