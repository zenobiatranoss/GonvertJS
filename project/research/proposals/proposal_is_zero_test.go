package proposals

import "testing"

func TestProposalIsZero(t *testing.T) {
	if !(Proposal{}).IsZero() {
		t.Fatal("expected")
	}
}
