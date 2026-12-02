package scheduler

import "testing"

func TestQueueLen(t *testing.T) {
	var q Queue
	if q.Len() != 0 {
		t.Fatal(q.Len())
	}
}
