package flaketriage

import "testing"

func TestTriageEmpty(t *testing.T) {
	var tr Triage
	if len(tr.List()) != 0 {
		t.Fatal("expected empty")
	}
}
