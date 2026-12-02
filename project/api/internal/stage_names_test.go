package internal

import "testing"

func TestStageNames(t *testing.T) {
	if len(StageNames()) != 5 {
		t.Fatal(StageNames())
	}
}
