package contributions

import "testing"

func TestChecklistLabel(t *testing.T) {
	i := ChecklistItem{Label: "l"}
	if i.Label != "l" {
		t.Fatalf("%#v", i)
	}
}
