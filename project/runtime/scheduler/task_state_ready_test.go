package scheduler

import "testing"

func TestTaskReady(t *testing.T) {
	if TaskReady == "" {
		t.Fatal("empty")
	}
}
