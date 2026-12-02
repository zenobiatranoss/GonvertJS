package proposals

import "testing"

func TestProposalStatus(t *testing.T) {
	p := Proposal{Status: "draft"}
	if p.Status != "draft" {
		t.Fatalf("%#v", p)
	}
}
