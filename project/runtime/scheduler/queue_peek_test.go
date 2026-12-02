package scheduler

import "testing"

func TestQueuePeek(t *testing.T) {
	var q Queue
	q.Push(Task{ID: 1})
	t1, ok := q.Peek()
	if !ok || t1.ID != 1 || q.Len() != 1 {
		t.Fatalf("%#v %v %d", t1, ok, q.Len())
	}
}
