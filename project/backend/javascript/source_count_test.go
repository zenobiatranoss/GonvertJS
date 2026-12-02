package javascript

import "testing"

func TestSourceCount(t *testing.T) {
	if SourceCount([]SourceFile{{}}) != 1 {
		t.Fatal("bad")
	}
}
