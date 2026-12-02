package decisions

import "testing"

func TestTitles(t *testing.T) {
	if Titles([]Record{{Title: "T"}})[0] != "T" {
		t.Fatal("bad")
	}
}
