package scheduler

import "testing"

func TestRuntimeQueue(t *testing.T) {
	r := NewRuntime()
	r.Queue.Push(Task{ID: 1})
	if r.Queue.Len() != 1 {
		t.Fatal(r.Queue.Len())
	}
}
