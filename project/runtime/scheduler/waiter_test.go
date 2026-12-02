package scheduler

import "testing"

func TestWaiter(t *testing.T) {
	w := Waiter{TaskID: 1, Reason: "chan"}
	if w.Reason != "chan" {
		t.Fatalf("unexpected: %#v", w)
	}
}
