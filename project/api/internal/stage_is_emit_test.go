package internal

import "testing"

func TestStageIsEmit(t *testing.T) {
	if !StageEmit.IsEmit() {
		t.Fatal("expected")
	}
}
