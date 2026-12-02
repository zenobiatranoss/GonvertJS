package guides

import "testing"

func TestIndex(t *testing.T) {
	var idx Index
	idx.Add(Guide{Title: "Getting Started", Path: "guides/start.md", Topic: "intro"})
	if len(idx.List()) != 1 {
		t.Fatal("expected guide")
	}
}
