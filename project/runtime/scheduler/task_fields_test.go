package scheduler

import "testing"

func TestTaskFields(t *testing.T) {
	tk := Task{ID: 9, Name: "n", State: TaskRunning}
	if tk.Name != "n" {
		t.Fatalf("%#v", tk)
	}
}
