package proposals

import "testing"

func TestProposalHasTitle(t *testing.T) {
	if !(Proposal{Title: "t"}).HasTitle() {
		t.Fatal("expected")
	}
}
