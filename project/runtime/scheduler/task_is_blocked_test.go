package scheduler

import "testing"

func TestTaskIsBlocked(t *testing.T) {
	if !(Task{State: TaskBlocked}).IsBlocked() {
		t.Fatal("expected")
	}
}
