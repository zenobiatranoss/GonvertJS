package releasenotes

import "testing"

func TestNoteIsZero(t *testing.T) {
	if !(Note{}).IsZero() {
		t.Fatal("expected")
	}
}
