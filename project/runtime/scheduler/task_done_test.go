package scheduler

import "testing"

func TestTaskDone(t *testing.T) {
	if TaskDone == "" {
		t.Fatal("empty")
	}
}
