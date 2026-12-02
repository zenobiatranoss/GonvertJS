package experiments

import "testing"

func TestExperimentIsZero(t *testing.T) {
	if !(Experiment{}).IsZero() {
		t.Fatal("expected")
	}
}
