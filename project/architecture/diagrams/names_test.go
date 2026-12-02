package diagrams

import "testing"

func TestNames(t *testing.T) {
	if Names([]Diagram{{Name: "d"}})[0] != "d" {
		t.Fatal("bad")
	}
}
