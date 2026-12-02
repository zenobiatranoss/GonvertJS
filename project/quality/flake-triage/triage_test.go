package flaketriage

import "testing"

func TestTriage(t *testing.T) {
	var tr Triage
	tr.Add(Flake{TestName: "TestX", Reason: "timeout", Status: "open"})
	if len(tr.List()) != 1 {
		t.Fatal("expected flake")
	}
}
