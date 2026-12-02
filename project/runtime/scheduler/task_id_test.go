package scheduler

import "testing"

func TestTaskID(t *testing.T) {
	tk := Task{ID: 42}
	if tk.ID != 42 {
		t.Fatalf("%#v", tk)
	}
}
