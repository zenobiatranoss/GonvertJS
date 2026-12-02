package cli

import "testing"

func TestFlagIsZero(t *testing.T) {
	if !(Flag{}).IsZero() {
		t.Fatal("expected")
	}
}
