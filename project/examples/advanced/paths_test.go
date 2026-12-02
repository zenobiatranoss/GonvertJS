package advanced

import "testing"

func TestPaths(t *testing.T) {
	if Paths([]Example{{Path: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
