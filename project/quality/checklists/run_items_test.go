package checklists

import "testing"

func TestRunItems(t *testing.T) {
	r := Run{Items: []Item{{}}}
	if len(r.Items) != 1 {
		t.Fatalf("%#v", r)
	}
}
