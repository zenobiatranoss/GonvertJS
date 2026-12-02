package contributions

import "testing"

func TestLabels(t *testing.T) {
	if Labels([]ChecklistItem{{Label: "l"}})[0] != "l" {
		t.Fatal("bad")
	}
}
