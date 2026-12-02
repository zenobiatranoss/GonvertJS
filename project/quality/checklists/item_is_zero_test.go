package checklists

import "testing"

func TestItemIsZero(t *testing.T) {
	if !(Item{}).IsZero() {
		t.Fatal("expected")
	}
}
