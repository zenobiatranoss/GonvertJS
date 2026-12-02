package cli

import "testing"

func TestHasFlag(t *testing.T) {
	if !HasFlag([]Flag{{Name: "n"}}, "n") {
		t.Fatal("expected")
	}
}
