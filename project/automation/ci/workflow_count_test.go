package ci

import "testing"

func TestWorkflowCount(t *testing.T) {
	if WorkflowCount([]Workflow{{}}) != 1 {
		t.Fatal("bad")
	}
}
