package ci

import "testing"

func TestGateIsZero(t *testing.T) {
	if !(Gate{}).IsZero() {
		t.Fatal("expected")
	}
}
