package cli

import "testing"

func TestCommandIsZero(t *testing.T) {
	if !(Command{}).IsZero() {
		t.Fatal("expected")
	}
}
