package coverage

import "testing"

func TestThresholdEdge(t *testing.T) {
	th := Threshold{Minimum: 0}
	if !th.Pass(Report{Percent: 0}) {
		t.Fatal("expected pass")
	}
}
