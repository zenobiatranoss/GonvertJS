package maintenance

import "testing"

func TestPlanEmpty(t *testing.T) {
	var p Plan
	if len(p.List()) != 0 {
		t.Fatal("expected empty")
	}
}
