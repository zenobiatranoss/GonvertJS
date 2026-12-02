package reference

import "testing"

func TestIndex(t *testing.T) {
	var idx Index
	idx.Add(Entry{Name: "CLI", Path: "reference/cli.md", Summary: "CLI ref"})
	if len(idx.List()) != 1 {
		t.Fatal("expected entry")
	}
}
