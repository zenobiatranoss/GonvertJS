package checklists

import "testing"

func TestItemIsRequired(t *testing.T) {
	if !(Item{Required: true}).IsRequired() {
		t.Fatal("expected")
	}
}
