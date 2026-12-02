package checklists

import "testing"

func TestRunCount(t *testing.T) {
	r := Run{Items: []Item{{}, {}}}
	if r.Count() != 2 {
		t.Fatal(r.Count())
	}
}
