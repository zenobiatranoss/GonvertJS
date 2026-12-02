package specs

import "testing"

func TestIDs(t *testing.T) {
	if IDs([]Spec{{ID: "1"}})[0] != "1" {
		t.Fatal("bad")
	}
}
