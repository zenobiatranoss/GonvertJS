package coverage

import "testing"

func TestThresholdMinimum(t *testing.T) {
	th := Threshold{Minimum: 10}
	if th.Minimum != 10 {
		t.Fatalf("%#v", th)
	}
}
