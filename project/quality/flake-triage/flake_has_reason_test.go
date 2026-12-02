package flaketriage

import "testing"

func TestFlakeHasReason(t *testing.T) {
	if !(Flake{Reason: "r"}).HasReason() {
		t.Fatal("expected")
	}
}
