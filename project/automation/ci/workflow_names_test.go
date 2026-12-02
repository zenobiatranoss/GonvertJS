package ci

import "testing"

func TestWorkflowNames(t *testing.T) {
	got := WorkflowNames([]Workflow{{Name: "a"}, {Name: "b"}})
	if len(got) != 2 {
		t.Fatalf("%#v", got)
	}
}
