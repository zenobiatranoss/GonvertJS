package experiments

import "testing"

func TestResultNotes(t *testing.T) {
	r := Result{Notes: "n"}
	if r.Notes != "n" {
		t.Fatalf("%#v", r)
	}
}
