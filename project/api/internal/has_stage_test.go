package internal

import "testing"

func TestHasStage(t *testing.T) {
	if !HasStage(StageNames(), StageParse) {
		t.Fatal("expected")
	}
}
