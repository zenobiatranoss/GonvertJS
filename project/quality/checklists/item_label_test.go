package checklists

import "testing"

func TestItemLabelValue(t *testing.T) {
	i := Item{Label: "l"}
	if i.Label != "l" {
		t.Fatalf("%#v", i)
	}
}
