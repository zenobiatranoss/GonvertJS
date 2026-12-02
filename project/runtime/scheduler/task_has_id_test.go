package scheduler

import "testing"

func TestTaskHasID(t *testing.T) {
	if !(Task{ID: 1}).HasID() {
		t.Fatal("expected")
	}
}
