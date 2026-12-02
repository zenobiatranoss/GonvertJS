package scheduler

import "testing"

func TestTaskStates(t *testing.T) {
	states := []TaskState{TaskReady, TaskRunning, TaskBlocked, TaskDone}
	seen := map[TaskState]bool{}
	for _, s := range states {
		if s == "" || seen[s] {
			t.Fatalf("bad state %q", s)
		}
		seen[s] = true
	}
}
