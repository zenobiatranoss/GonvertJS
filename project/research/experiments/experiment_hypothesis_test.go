package experiments

import "testing"

func TestExperimentHypothesis(t *testing.T) {
	e := Experiment{Hypothesis: "h"}
	if e.Hypothesis != "h" {
		t.Fatalf("%#v", e)
	}
}
