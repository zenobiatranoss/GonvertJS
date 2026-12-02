package threatmodels

import "testing"

func TestThreatIsZero(t *testing.T) {
	if !(Threat{}).IsZero() {
		t.Fatal("expected")
	}
}
