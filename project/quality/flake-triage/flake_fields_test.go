package flaketriage

import "testing"

func TestFlakeFields(t *testing.T) {
	f := Flake{TestName: "T", Reason: "r", Status: "open"}
	if f.Reason != "r" {
		t.Fatalf("%#v", f)
	}
}
