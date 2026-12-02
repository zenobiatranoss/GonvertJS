package threatmodels

import "testing"

func TestThreatFields(t *testing.T) {
	t0 := Threat{ID: "i", Asset: "a", Description: "d", Mitigation: "m"}
	if t0.Mitigation != "m" {
		t.Fatalf("%#v", t0)
	}
}
