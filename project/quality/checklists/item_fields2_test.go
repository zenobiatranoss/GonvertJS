package checklists

import "testing"

func TestItemLabel(t *testing.T) {
	i := Item{Label: "x"}
	if i.Label != "x" {
		t.Fatalf("%#v", i)
	}
}
