package flaketriage

import "testing"

func TestHasStatus(t *testing.T) {
	if !HasStatus([]Flake{{Status: string(StatusOpen)}}, StatusOpen) {
		t.Fatal("expected")
	}
}
