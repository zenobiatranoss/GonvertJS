package experiments

import "testing"

func TestResultExperiment(t *testing.T) {
	r := Result{Experiment: "e"}
	if r.Experiment != "e" {
		t.Fatalf("%#v", r)
	}
}
