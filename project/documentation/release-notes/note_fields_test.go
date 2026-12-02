package releasenotes

import "testing"

func TestNoteFields(t *testing.T) {
	n := Note{Version: "1", Summary: "s", Path: "p"}
	if n.Path != "p" {
		t.Fatalf("%#v", n)
	}
}
