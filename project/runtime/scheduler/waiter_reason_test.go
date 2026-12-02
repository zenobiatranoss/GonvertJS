package scheduler

import "testing"

func TestWaiterReason(t *testing.T) {
	w := Waiter{Reason: "r"}
	if w.Reason != "r" {
		t.Fatalf("%#v", w)
	}
}
