package javascript

import "testing"

func TestSourcePaths(t *testing.T) {
	if SourcePaths([]SourceFile{{Path: "p"}})[0] != "p" {
		t.Fatal("bad")
	}
}
