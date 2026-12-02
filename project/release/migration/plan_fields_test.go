package migration

import "testing"

func TestPlanFields(t *testing.T) {
	var p Plan
	p.Add(Step{From: "1", To: "2"})
	if len(p.List()) != 1 {
		t.Fatal("expected")
	}
}
