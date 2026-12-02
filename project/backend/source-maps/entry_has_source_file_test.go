package sourcemaps

import "testing"

func TestEntryHasSourceFile(t *testing.T) {
	if !(Entry{SourceFile: "f.go"}).HasSourceFile() {
		t.Fatal("expected")
	}
}
