package specs

import "testing"

func TestTitles(t *testing.T) {
	if Titles([]Spec{{Title: "T"}})[0] != "T" {
		t.Fatal("bad")
	}
}
