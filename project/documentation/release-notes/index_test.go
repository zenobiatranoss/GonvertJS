package releasenotes

import "testing"

func TestIndex(t *testing.T) {
	var idx Index
	idx.Add(Note{Version: "1.0.0"})
	if len(idx.List()) != 1 {
		t.Fatal("expected")
	}
}
