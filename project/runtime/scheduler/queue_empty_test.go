package scheduler

import "testing"

func TestQueueEmpty(t *testing.T) {
	var q Queue
	if !q.Empty() {
		t.Fatal("expected")
	}
}
