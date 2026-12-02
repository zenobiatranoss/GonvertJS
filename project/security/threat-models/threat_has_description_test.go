package threatmodels

import "testing"

func TestThreatHasDescription(t *testing.T) {
	if !(Threat{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
