package flaketriage

import "testing"

func TestCountOpen(t *testing.T) {
	if CountOpen([]Flake{{Status: string(StatusOpen)}}) != 1 {
		t.Fatal("bad")
	}
}
