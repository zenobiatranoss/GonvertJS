package checklists

import "testing"

func TestAllDone(t *testing.T) {
	r := Run{Items: []Item{{Done: true}, {Done: true}}}
	if !r.AllDone() {
		t.Fatal("expected")
	}
}
