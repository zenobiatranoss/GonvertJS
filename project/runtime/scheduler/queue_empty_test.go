package scheduler

import "testing"

func TestQueueEmpty(t *testing.T) {
	var q Queue
	if !q.Empty() {
		t.Fatal("expected empty")
	}
	q.Push(Task{})
	if q.Empty() {
		t.Fatal("expected non-empty")
	}
}
