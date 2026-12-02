package proposals

import "testing"

func TestTitles(t *testing.T) {
	if Titles([]Proposal{{Title: "T"}})[0] != "T" {
		t.Fatal("bad")
	}
}
