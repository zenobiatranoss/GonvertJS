package tutorials

import "testing"

func TestIndex(t *testing.T) {
	var idx Index
	idx.Add(Tutorial{Title: "Hello", Level: "beginner", Path: "t.md"})
	if len(idx.List()) != 1 {
		t.Fatal("expected tutorial")
	}
}
