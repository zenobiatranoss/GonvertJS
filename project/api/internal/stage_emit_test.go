package internal

import "testing"

func TestStageEmit(t *testing.T) {
	if StageEmit == "" {
		t.Fatal("empty")
	}
}
