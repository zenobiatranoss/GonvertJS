package reference

import "testing"

func TestEntryPath(t *testing.T) {
	e := Entry{Path: "p"}
	if e.Path != "p" {
		t.Fatalf("%#v", e)
	}
}
