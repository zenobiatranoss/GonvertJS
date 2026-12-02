package proposals

import "testing"

func TestProposalFields(t *testing.T) {
	p := Proposal{ID: "1", Title: "t", Status: "draft", Summary: "s"}
	if p.Summary != "s" {
		t.Fatalf("%#v", p)
	}
}
