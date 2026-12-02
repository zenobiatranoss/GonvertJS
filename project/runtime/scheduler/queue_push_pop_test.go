package scheduler

import "testing"

func TestQueuePushPop(t *testing.T) {
	var q Queue
	q.Push(Task{ID: 1})
	tk, ok := q.Pop()
	if !ok || tk.ID != 1 {
		t.Fatalf("%#v %v", tk, ok)
	}
}
