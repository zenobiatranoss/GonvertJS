package scheduler

import "testing"

func TestQueue(t *testing.T) {
	var q Queue
	q.Push(Task{ID: 1})
	q.Push(Task{ID: 2})
	if q.Len() != 2 {
		t.Fatalf("len=%d", q.Len())
	}
	task, ok := q.Pop()
	if !ok || task.ID != 1 {
		t.Fatalf("got %#v %v", task, ok)
	}
	_, _ = q.Pop()
	_, ok = q.Pop()
	if ok {
		t.Fatal("expected empty")
	}
}
