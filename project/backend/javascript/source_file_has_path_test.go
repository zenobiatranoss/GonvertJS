package javascript

import "testing"

func TestSourceFileHasPath(t *testing.T) {
	if !(SourceFile{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
