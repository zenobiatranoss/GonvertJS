package scheduler

import "testing"

func TestTaskIsRunning(t *testing.T) {
	if !(Task{State: TaskRunning}).IsRunning() {
		t.Fatal("expected")
	}
}
