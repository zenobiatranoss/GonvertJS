package threatmodels

import "testing"

func TestThreatHasMitigation(t *testing.T) {
	if !(Threat{Mitigation: "m"}).HasMitigation() {
		t.Fatal("expected")
	}
}
