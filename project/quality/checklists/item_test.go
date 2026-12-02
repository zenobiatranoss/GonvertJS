package checklists

import "testing"

func TestItemFields(t *testing.T) {
	i := Item{Label: "l", Required: true, Done: false}
	if i.Done {
		t.Fatalf("%#v", i)
	}
}
