package decisions

import "testing"

func TestIDs(t *testing.T) {
	if IDs([]Record{{ID: "1"}})[0] != "1" {
		t.Fatal("bad")
	}
}
