package releasenotes

import "testing"

func TestNoteHasPath(t *testing.T) {
	if !(Note{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
