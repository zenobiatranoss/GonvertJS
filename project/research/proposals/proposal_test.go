package proposals

import "testing"

func TestProposal(t *testing.T) {
	p := Proposal{ID: "P1", Title: "T", Status: "draft"}
	if p.ID != "P1" {
		t.Fatalf("unexpected: %#v", p)
	}
}
