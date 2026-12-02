package coverage

import "testing"

func TestThresholdPassExact(t *testing.T) {
	th := Threshold{Minimum: 1}
	if !th.Pass(Report{Percent: 1}) {
		t.Fatal("expected pass")
	}
}
