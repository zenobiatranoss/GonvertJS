package experiments

import "testing"

func TestResult(t *testing.T) {
	r := Result{Experiment: "e", Outcome: "ok"}
	if r.Outcome != "ok" {
		t.Fatalf("%#v", r)
	}
}
