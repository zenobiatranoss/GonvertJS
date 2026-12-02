package checklists

import "testing"

func TestItemRequired(t *testing.T) {
	i := Item{Required: true}
	if !i.Required {
		t.Fatalf("%#v", i)
	}
}
