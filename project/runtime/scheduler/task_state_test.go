package scheduler

import "testing"

func TestTaskState(t *testing.T) {
	if TaskReady == TaskDone {
		t.Fatal("same")
	}
}
