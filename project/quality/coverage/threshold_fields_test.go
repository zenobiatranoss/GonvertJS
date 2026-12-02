package coverage

import "testing"

func TestThresholdFields(t *testing.T) {
	th := Threshold{Name: "n", Minimum: 50}
	if th.Name != "n" {
		t.Fatalf("%#v", th)
	}
}
