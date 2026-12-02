package sourcemaps

import "testing"

func TestEntryValid(t *testing.T) {
	if !(Entry{GeneratedLine: 1, SourceLine: 1}).Valid() {
		t.Fatal("valid")
	}
	if (Entry{}).Valid() {
		t.Fatal("invalid")
	}
}
