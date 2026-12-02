package javascript

import "testing"

func TestSourceFileHasMap(t *testing.T) {
	if !(SourceFile{Map: "m"}).HasMap() {
		t.Fatal("expected")
	}
}
