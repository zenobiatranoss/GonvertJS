package cli

import "testing"

func TestFlagHasName(t *testing.T) {
	if !(Flag{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
