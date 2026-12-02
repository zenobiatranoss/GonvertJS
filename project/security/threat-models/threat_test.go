package threatmodels

import "testing"

func TestThreat(t *testing.T) {
	th := Threat{ID: "T1", Asset: "a", Description: "d", Mitigation: "m"}
	if th.ID == "" {
		t.Fatalf("%#v", th)
	}
}
