package experiments

import "testing"

func TestExperimentFields(t *testing.T) {
	e := Experiment{Name: "n", Hypothesis: "h", Status: "s"}
	if e.Status != "s" {
		t.Fatalf("%#v", e)
	}
}
