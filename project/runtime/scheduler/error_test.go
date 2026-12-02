package scheduler

import "testing"

func TestTaskError(t *testing.T) {
	e := &TaskError{TaskID: 1, Reason: "panic"}
	if e.Error() != "task 1: panic" {
		t.Fatalf("got %q", e.Error())
	}
}
