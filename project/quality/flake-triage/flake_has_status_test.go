package flaketriage

import "testing"

func TestFlakeHasStatus(t *testing.T) {
	if !(Flake{Status: "open"}).HasStatus() {
		t.Fatal("expected")
	}
}
