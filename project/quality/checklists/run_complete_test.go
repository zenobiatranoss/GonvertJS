package checklists

import "testing"

func TestRunCompleteAllDone(t *testing.T) {
	r := Run{Items: []Item{{Required: true, Done: true}}}
	if !r.Complete() {
		t.Fatal("expected complete")
	}
}
