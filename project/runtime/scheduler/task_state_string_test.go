package scheduler

import "testing"

func TestTaskStateString(t *testing.T) {
	if TaskReady.String() != "ready" {
		t.Fatal(TaskReady.String())
	}
}
