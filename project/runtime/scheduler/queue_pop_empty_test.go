package scheduler

import "testing"

func TestQueuePopEmpty(t *testing.T) {
	var q Queue
	if _, ok := q.Pop(); ok {
		t.Fatal("expected false")
	}
}
