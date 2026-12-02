package audits

import "testing"

func TestIDs(t *testing.T) {
	if IDs([]Audit{{ID: "A"}})[0] != "A" {
		t.Fatal("bad")
	}
}
