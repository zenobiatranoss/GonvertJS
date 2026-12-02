package reference

import "testing"

func TestPaths(t *testing.T) {
	if Paths([]Entry{{Path: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
