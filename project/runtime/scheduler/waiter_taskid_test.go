package scheduler

import "testing"

func TestWaiterTaskID(t *testing.T) {
	w := Waiter{TaskID: 3}
	if w.TaskID != 3 {
		t.Fatalf("%#v", w)
	}
}
