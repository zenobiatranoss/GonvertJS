package checklists

import "testing"

func TestItemHasLabelValue(t *testing.T) {
	if !(Item{Label: "l"}).HasLabelValue() {
		t.Fatal("expected")
	}
}
