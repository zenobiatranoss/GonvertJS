package experiments

import "testing"

func TestExperiment(t *testing.T) {
	e := Experiment{Name: "e1", Hypothesis: "h", Status: "active"}
	if e.Name != "e1" {
		t.Fatalf("unexpected: %#v", e)
	}
}
