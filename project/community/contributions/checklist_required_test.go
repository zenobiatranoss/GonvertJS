package contributions

import "testing"

func TestChecklistRequired(t *testing.T) {
	i := ChecklistItem{Required: true}
	if !i.Required {
		t.Fatalf("%#v", i)
	}
}
