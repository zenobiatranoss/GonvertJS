package releasenotes

import "testing"

func TestNoteHasVersionSummary(t *testing.T) {
	if !(Note{Version: "v", Summary: "s"}).HasVersionSummary() {
		t.Fatal("expected")
	}
}
