package checklists

import "testing"

func TestRunClear(t *testing.T) {
	r := Run{Items: []Item{{}}}
	r.Clear()
	if r.Count() != 0 {
		t.Fatal(r.Count())
	}
}
