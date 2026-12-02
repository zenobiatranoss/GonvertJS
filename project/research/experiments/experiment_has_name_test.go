package experiments

import "testing"

func TestExperimentHasName(t *testing.T) {
	if !(Experiment{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
