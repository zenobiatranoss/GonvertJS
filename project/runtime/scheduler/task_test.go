package scheduler

import "testing"

func TestTask(t *testing.T) {
	task := Task{ID: 1, Name: "main", State: TaskReady}
	if task.State != TaskReady {
		t.Fatalf("%#v", task)
	}
}
