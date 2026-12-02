package tutorials

import "testing"

func TestTitles(t *testing.T) {
	if Titles([]Tutorial{{Title: "T"}})[0] != "T" {
		t.Fatal("bad")
	}
}
