package proposals

import "testing"

func TestIndexClear(t *testing.T) {
	var i Index
	i.Add(Proposal{})
	i.Clear()
	if len(i.List()) != 0 {
		t.Fatal("bad")
	}
}
