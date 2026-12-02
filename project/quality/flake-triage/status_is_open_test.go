package flaketriage

import "testing"

func TestIsOpen(t *testing.T) {
	if !IsOpen(StatusOpen) {
		t.Fatal("expected")
	}
}
