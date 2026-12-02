package checklists

import "testing"

func TestItemCount(t *testing.T) {
	if ItemCount([]Item{{}}) != 1 {
		t.Fatal("bad")
	}
}
