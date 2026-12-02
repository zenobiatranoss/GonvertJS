package scheduler

import "testing"

func TestTaskIsDone(t *testing.T) {
	if !(Task{State: TaskDone}).IsDone() {
		t.Fatal("expected")
	}
}
