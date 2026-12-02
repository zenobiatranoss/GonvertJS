package experiments

import "testing"

func TestNames(t *testing.T) {
	if Names([]Experiment{{Name: "e"}})[0] != "e" {
		t.Fatal("bad")
	}
}
