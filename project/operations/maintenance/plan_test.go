package maintenance

import "testing"

func TestPlan(t *testing.T) {
	var p Plan
	p.Add(Task{Name: "rotate logs", Schedule: "weekly", Owner: "ops"})
	if len(p.List()) != 1 {
		t.Fatal("expected task")
	}
}
