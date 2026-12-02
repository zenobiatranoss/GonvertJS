package scheduler

import "testing"

func TestQueueIDs(t *testing.T) {
	var q Queue
	q.Push(Task{ID: 1})
	q.Push(Task{ID: 2})
	ids := q.IDs()
	if len(ids) != 2 || ids[1] != 2 {
		t.Fatalf("%#v", ids)
	}
}
