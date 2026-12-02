package experiments

import "testing"

func TestExperimentStatus(t *testing.T) {
	e := Experiment{Name: "n", Hypothesis: "h", Status: "open"}
	if e.Status != "open" {
		t.Fatalf("%#v", e)
	}
}
