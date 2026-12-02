package javascript

import "testing"

func TestSourceFileHasPathAndMap(t *testing.T) {
	if !(SourceFile{Path: "p", Map: "m"}).HasPathAndMap() {
		t.Fatal("expected")
	}
}
