package sourcemaps

import "testing"

func TestEntryHasSource(t *testing.T) {
	if !(Entry{SourceLine: 1}).HasSource() {
		t.Fatal("expected")
	}
}
