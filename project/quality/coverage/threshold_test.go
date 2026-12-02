package coverage

import "testing"

func TestThresholdPass(t *testing.T) {
	th := Threshold{Name: "unit", Minimum: 80}
	if !th.Pass(Report{Name: "unit", Percent: 80}) {
		t.Fatal("expected pass")
	}
	if th.Pass(Report{Name: "unit", Percent: 79.9}) {
		t.Fatal("expected fail")
	}
}
