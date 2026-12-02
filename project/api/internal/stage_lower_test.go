package internal

import "testing"

func TestStageLower(t *testing.T) {
	if StageLower == "" {
		t.Fatal("empty")
	}
}
