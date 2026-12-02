package contributions

import "testing"

func TestChecklistItemFields(t *testing.T) {
	i := ChecklistItem{Label: "l", Required: false}
	if i.Required {
		t.Fatalf("%#v", i)
	}
}
