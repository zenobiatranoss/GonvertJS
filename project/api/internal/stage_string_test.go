package internal

import "testing"

func TestStageString(t *testing.T) {
	if StageParse.String() != "parse" {
		t.Fatal(StageParse.String())
	}
}
