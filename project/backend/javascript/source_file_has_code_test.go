package javascript

import "testing"

func TestSourceFileHasCode(t *testing.T) {
	if !(SourceFile{Code: "c"}).HasCode() {
		t.Fatal("expected")
	}
}
