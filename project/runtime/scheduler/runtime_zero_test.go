package scheduler

import "testing"

func TestRuntimeZero(t *testing.T) {
	var r Runtime
	if r.Queue.Len() != 0 {
		t.Fatal("expected empty")
	}
}
