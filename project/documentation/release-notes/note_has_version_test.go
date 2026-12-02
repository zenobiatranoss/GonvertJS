package releasenotes

import "testing"

func TestNoteHasVersion(t *testing.T) {
	if !(Note{Version: "v1"}).HasVersion() {
		t.Fatal("expected")
	}
}
