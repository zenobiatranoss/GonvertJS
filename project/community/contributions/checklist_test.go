package contributions

import "testing"

func TestChecklistItem(t *testing.T) {
	i := ChecklistItem{Label: "add tests", Required: true}
	if !i.Required {
		t.Fatalf("unexpected: %#v", i)
	}
}
