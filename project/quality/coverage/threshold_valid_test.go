package coverage

import "testing"

func TestThresholdValid(t *testing.T) {
	if !(Threshold{Minimum: 0}).Valid() {
		t.Fatal("expected")
	}
}
