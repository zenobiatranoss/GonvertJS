package maintenance

import "testing"

func TestPlanAdd(t *testing.T) {
	var p Plan
	p.Add(Task{Name: "t"})
	if len(p.List()) != 1 {
		t.Fatal("expected")
	}
}
