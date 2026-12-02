package guides

import "testing"

func TestTitles(t *testing.T) {
	if Titles([]Guide{{Title: "T"}})[0] != "T" {
		t.Fatal("bad")
	}
}
