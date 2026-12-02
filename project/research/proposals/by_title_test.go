package proposals

import "testing"

func TestByTitle(t *testing.T) {
	var i Index
	i.Add(Proposal{Title: "T"})
	p, ok := i.ByTitle("T")
	if !ok || p.Title != "T" {
		t.Fatalf("%#v %v", p, ok)
	}
}
