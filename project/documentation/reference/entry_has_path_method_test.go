package reference

import "testing"

func TestEntryHasPathField(t *testing.T) {
	if !(Entry{Path: "p"}).HasPathField() {
		t.Fatal("expected")
	}
}
