package contributions

import "testing"

func TestChecklistLen(t *testing.T) {
	items := []ChecklistItem{{}, {}}
	if len(items) != 2 {
		t.Fatal("bad")
	}
}
