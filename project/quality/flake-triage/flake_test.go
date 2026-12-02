package flaketriage

import "testing"

func TestFlake(t *testing.T) {
	f := Flake{TestName: "T", Reason: "race", Status: string(StatusOpen)}
	if f.TestName == "" {
		t.Fatalf("%#v", f)
	}
}
