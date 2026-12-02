package contributions

import "testing"

func TestItemHasLabelField(t *testing.T) {
	if !(ChecklistItem{Label: "l"}).HasLabelField() {
		t.Fatal("expected")
	}
}
