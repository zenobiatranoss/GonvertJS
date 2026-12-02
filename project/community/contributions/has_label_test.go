package contributions

import "testing"

func TestHasLabel(t *testing.T) {
	if !HasLabel([]ChecklistItem{{Label: "l"}}, "l") {
		t.Fatal("expected")
	}
}
