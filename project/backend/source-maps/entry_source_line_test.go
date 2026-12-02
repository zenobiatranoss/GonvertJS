package sourcemaps

import "testing"

func TestEntrySourceLine(t *testing.T) {
	e := Entry{SourceLine: 5}
	if e.SourceLine != 5 {
		t.Fatalf("%#v", e)
	}
}
