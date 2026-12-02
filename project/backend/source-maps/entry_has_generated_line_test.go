package sourcemaps

import "testing"

func TestEntryHasGeneratedLine(t *testing.T) {
	if !(Entry{GeneratedLine: 1}).HasGeneratedLine() {
		t.Fatal("expected")
	}
}
