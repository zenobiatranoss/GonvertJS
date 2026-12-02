package contributions

import "testing"

func TestChecklistItemIsRequired(t *testing.T) {
	if !(ChecklistItem{Required: true}).IsRequired() {
		t.Fatal("expected")
	}
}
