package threatmodels

import "testing"

func TestModelEmpty(t *testing.T) {
	var m Model
	if len(m.List()) != 0 {
		t.Fatal("expected empty")
	}
}
