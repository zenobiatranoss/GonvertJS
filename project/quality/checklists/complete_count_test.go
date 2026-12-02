package checklists

import "testing"

func TestCompleteCount(t *testing.T) {
	r := Run{Items: []Item{{Done: true}, {Done: false}}}
	if r.CompleteCount() != 1 {
		t.Fatal(r.CompleteCount())
	}
}
