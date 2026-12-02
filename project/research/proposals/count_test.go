package proposals

import "testing"

func TestIndexCount(t *testing.T) {
	var i Index
	i.Add(Proposal{})
	if i.Count() != 1 {
		t.Fatal(i.Count())
	}
}
