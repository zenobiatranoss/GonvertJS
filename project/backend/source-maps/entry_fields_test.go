package sourcemaps

import "testing"

func TestEntryFields(t *testing.T) {
	e := Entry{GeneratedLine: 1, SourceFile: "a.go"}
	if e.SourceFile != "a.go" {
		t.Fatalf("%#v", e)
	}
}
