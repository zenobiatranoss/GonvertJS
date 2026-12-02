package threatmodels

import "testing"

func TestIDs(t *testing.T) {
	if IDs([]Threat{{ID: "T1"}})[0] != "T1" {
		t.Fatal("bad")
	}
}
