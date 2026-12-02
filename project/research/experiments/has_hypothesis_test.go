package experiments

import "testing"

func TestExperimentHasHypothesis(t *testing.T) {
	if !(Experiment{Hypothesis: "h"}).HasHypothesis() {
		t.Fatal("expected")
	}
}
