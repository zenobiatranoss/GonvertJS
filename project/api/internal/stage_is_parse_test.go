package internal

import "testing"

func TestStageIsParse(t *testing.T) {
	if !StageParse.IsParse() {
		t.Fatal("expected")
	}
}
