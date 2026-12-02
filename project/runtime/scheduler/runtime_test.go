package scheduler

import "testing"

func TestNewRuntime(t *testing.T) {
	r := NewRuntime()
	if r == nil {
		t.Fatal("expected runtime")
	}
	if r.Queue.Len() != 0 {
		t.Fatal("expected empty queue")
	}
}
