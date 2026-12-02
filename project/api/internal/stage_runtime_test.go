package internal

import "testing"

func TestStageRuntime(t *testing.T) {
	if StageRuntime == "" {
		t.Fatal("empty")
	}
}
