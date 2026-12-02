package threatmodels

import "testing"

func TestThreatAsset(t *testing.T) {
	t0 := Threat{Asset: "a"}
	if t0.Asset != "a" {
		t.Fatalf("%#v", t0)
	}
}
