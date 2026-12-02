package scheduler

import "testing"

func TestTaskRunning(t *testing.T) {
	if TaskRunning == "" {
		t.Fatal("empty")
	}
}
