package checklists

import "testing"

func TestItem(t *testing.T) {
	i := Item{Label: "test", Required: true}
	if !i.Required || i.Done {
		t.Fatalf("unexpected: %#v", i)
	}
}
