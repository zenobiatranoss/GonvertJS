package scheduler

import "testing"

func TestQueueClear(t *testing.T) {
	var q Queue
	q.Push(Task{})
	q.Clear()
	if q.Len() != 0 {
		t.Fatal(q.Len())
	}
}
