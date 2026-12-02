package experiments

import "testing"

func TestResultOutcome(t *testing.T) {
	r := Result{Outcome: "ok"}
	if r.Outcome != "ok" {
		t.Fatalf("%#v", r)
	}
}
