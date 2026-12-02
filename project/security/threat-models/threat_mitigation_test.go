package threatmodels

import "testing"

func TestThreatMitigation(t *testing.T) {
	t0 := Threat{Mitigation: "m"}
	if t0.Mitigation != "m" {
		t.Fatalf("%#v", t0)
	}
}
