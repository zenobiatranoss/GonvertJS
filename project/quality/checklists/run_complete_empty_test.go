package checklists

import "testing"

func TestRunCompleteEmpty(t *testing.T) {
	r := Run{}
	if !r.Complete() {
		t.Fatal("expected complete")
	}
}
