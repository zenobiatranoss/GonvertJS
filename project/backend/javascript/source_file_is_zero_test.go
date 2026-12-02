package javascript

import "testing"

func TestSourceFileIsZero(t *testing.T) {
	if !(SourceFile{}).IsZero() {
		t.Fatal("expected")
	}
}
