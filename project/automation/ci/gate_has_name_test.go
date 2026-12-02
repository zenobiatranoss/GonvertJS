package ci

import "testing"

func TestGateHasName(t *testing.T) {
	if !(Gate{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
