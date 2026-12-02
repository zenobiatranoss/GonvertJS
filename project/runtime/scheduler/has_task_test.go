package scheduler

import "testing"

func TestQueueHasTask(t *testing.T) {
	var q Queue
	q.Push(Task{ID: 1})
	if !q.HasTask(1) || q.HasTask(2) {
		t.Fatal("bad")
	}
}
