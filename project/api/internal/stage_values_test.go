package internal

import "testing"

func TestStageValues(t *testing.T) {
	if string(StageParse) != "parse" {
		t.Fatal(StageParse)
	}
}
