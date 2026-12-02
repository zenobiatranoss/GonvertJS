package checklists

import "testing"

func TestItemHasLabel(t *testing.T) {
	if !(Item{Label: "l"}).HasLabel() {
		t.Fatal("expected")
	}
}
