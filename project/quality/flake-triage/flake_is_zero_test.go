package flaketriage

import "testing"

func TestFlakeIsZero(t *testing.T) {
	if !(Flake{}).IsZero() {
		t.Fatal("expected")
	}
}
