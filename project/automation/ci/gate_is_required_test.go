package ci

import "testing"

func TestGateIsRequired(t *testing.T) {
	if !(Gate{Required: true}).IsRequired() {
		t.Fatal("expected")
	}
}
