package javascript

import "testing"

func TestSourceFileHasSourceMap(t *testing.T) {
	if !(SourceFile{Map: "m"}).HasSourceMap() {
		t.Fatal("expected")
	}
}
