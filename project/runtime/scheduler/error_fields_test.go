package scheduler

import "testing"

func TestTaskErrorFields(t *testing.T) {
	e := &TaskError{TaskID: 7, Reason: "r"}
	if e.TaskID != 7 {
		t.Fatalf("%#v", e)
	}
}
