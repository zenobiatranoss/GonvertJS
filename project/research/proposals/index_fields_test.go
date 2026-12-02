package proposals

import "testing"

func TestIndexAdd(t *testing.T) {
	var idx Index
	idx.Add(Proposal{ID: "1"})
	if len(idx.List()) != 1 {
		t.Fatal("expected")
	}
}
