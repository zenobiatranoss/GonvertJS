package checklists

import "testing"

func TestRequiredItems(t *testing.T) {
	r := Run{Items: []Item{{Required: true}, {Required: false}}}
	if len(r.RequiredItems()) != 1 {
		t.Fatal("bad")
	}
}
