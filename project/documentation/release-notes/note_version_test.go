package releasenotes

import "testing"

func TestNoteVersion(t *testing.T) {
	n := Note{Version: "v"}
	if n.Version != "v" {
		t.Fatalf("%#v", n)
	}
}
