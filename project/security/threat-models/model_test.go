package threatmodels

import "testing"

func TestModel(t *testing.T) {
	var m Model
	m.Add(Threat{ID: "T1", Asset: "runtime", Description: "x", Mitigation: "y"})
	if len(m.List()) != 1 {
		t.Fatal("expected threat")
	}
}
