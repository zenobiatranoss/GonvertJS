package releasenotes

import "testing"

func TestNoteHasSummary(t *testing.T) {
	if !(Note{Summary: "s"}).HasSummary() {
		t.Fatal("expected")
	}
}
