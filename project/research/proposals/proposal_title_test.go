package proposals

import "testing"

func TestProposalTitle(t *testing.T) {
	p := Proposal{Title: "t"}
	if p.Title != "t" {
		t.Fatalf("%#v", p)
	}
}
