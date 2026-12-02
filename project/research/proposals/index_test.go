package proposals

import "testing"

func TestIndex(t *testing.T) {
	var idx Index
	idx.Add(Proposal{ID: "P1", Title: "T", Status: "draft"})
	if len(idx.List()) != 1 {
		t.Fatal("expected proposal")
	}
}
