package experiments

import "testing"

func TestExperimentHasStatus(t *testing.T) {
	if !(Experiment{Status: "s"}).HasStatus() {
		t.Fatal("expected")
	}
}
