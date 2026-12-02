package scheduler

import "testing"

func TestQueueCount(t *testing.T) {
	var q Queue
	q.Push(Task{})
	if q.Count() != 1 {
		t.Fatal(q.Count())
	}
}
