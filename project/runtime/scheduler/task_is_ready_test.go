package scheduler

import "testing"

func TestTaskIsReady(t *testing.T) {
	if !(Task{State: TaskReady}).IsReady() {
		t.Fatal("expected")
	}
}
