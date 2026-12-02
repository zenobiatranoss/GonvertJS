package migration

import "testing"

func TestPlan(t *testing.T) {
	var p Plan
	p.Add(Step{From: "1.0.0", To: "1.1.0", Description: "update"})
	if len(p.List()) != 1 {
		t.Fatal("expected step")
	}
}
