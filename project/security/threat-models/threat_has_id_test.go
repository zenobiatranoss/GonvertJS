package threatmodels

import "testing"

func TestThreatHasID(t *testing.T) {
	if !(Threat{ID: "T1"}).HasID() {
		t.Fatal("expected")
	}
}
