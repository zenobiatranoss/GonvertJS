package proposals

import "testing"

func TestProposalHasStatus(t *testing.T) {
	if !(Proposal{Status: "open"}).HasStatus() {
		t.Fatal("expected")
	}
}
