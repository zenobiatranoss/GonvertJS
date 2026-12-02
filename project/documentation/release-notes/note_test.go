package releasenotes

import "testing"

func TestNote(t *testing.T) {
	n := Note{Version: "1.0.0", Summary: "initial", Path: "notes/1.0.0.md"}
	if n.Version != "1.0.0" {
		t.Fatalf("unexpected: %#v", n)
	}
}
