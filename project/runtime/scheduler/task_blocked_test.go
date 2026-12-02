package scheduler

import "testing"

func TestTaskBlocked(t *testing.T) {
	if TaskBlocked == "" {
		t.Fatal("empty")
	}
}
