package proposals

import "testing"

func TestProposalHasSummary(t *testing.T) {
	if !(Proposal{Summary: "s"}).HasSummary() {
		t.Fatal("expected")
	}
}
