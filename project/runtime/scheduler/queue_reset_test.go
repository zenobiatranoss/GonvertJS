package scheduler

import "testing"

func TestQueueReset(t *testing.T) {
	var q Queue
	q.Push(Task{})
	q.Reset()
	if !q.Empty() {
		t.Fatal("expected")
	}
}
