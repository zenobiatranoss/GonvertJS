package flaketriage

import "testing"

func TestStatusString(t *testing.T) {
	if string(StatusOpen) != "open" {
		t.Fatal(StatusOpen)
	}
}
