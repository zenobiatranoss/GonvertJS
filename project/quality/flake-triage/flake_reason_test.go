package flaketriage

import "testing"

func TestFlakeReason(t *testing.T) {
	f := Flake{Reason: "r"}
	if f.Reason != "r" {
		t.Fatalf("%#v", f)
	}
}
