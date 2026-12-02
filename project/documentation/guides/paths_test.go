package guides

import "testing"

func TestPaths(t *testing.T) {
	if Paths([]Guide{{Path: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
