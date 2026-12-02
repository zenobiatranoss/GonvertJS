package threatmodels

import "testing"

func TestThreatHasAsset(t *testing.T) {
	if !(Threat{Asset: "a"}).HasAsset() {
		t.Fatal("expected")
	}
}
