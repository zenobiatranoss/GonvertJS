package migration

import "testing"

func TestStepNames(t *testing.T) {
	got := StepNames([]Step{{From: "a", To: "b"}})
	if got[0] != "a->b" {
		t.Fatalf("%#v", got)
	}
}
