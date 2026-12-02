package contributions

import "testing"

func TestChecklistItemIsZero(t *testing.T) {
	if !(ChecklistItem{}).IsZero() {
		t.Fatal("expected")
	}
}
