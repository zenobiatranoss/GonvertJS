package releasenotes

import "testing"

func TestNoteHasPathField(t *testing.T) {
	if !(Note{Path: "p"}).HasPathField() {
		t.Fatal("expected")
	}
}
