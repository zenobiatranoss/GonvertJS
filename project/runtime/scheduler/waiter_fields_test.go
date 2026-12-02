package scheduler

import "testing"

func TestWaiterFields(t *testing.T) {
	w := Waiter{TaskID: 5, Reason: "r"}
	if w.TaskID != 5 {
		t.Fatalf("%#v", w)
	}
}
