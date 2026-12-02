package flaketriage

import "testing"

func TestFlakeStatus(t *testing.T) {
	f := Flake{Status: "open"}
	if f.Status != "open" {
		t.Fatalf("%#v", f)
	}
}
