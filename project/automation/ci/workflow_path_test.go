package ci

import "testing"

func TestWorkflowPath(t *testing.T) {
	w := Workflow{Path: "p"}
	if w.Path != "p" {
		t.Fatalf("%#v", w)
	}
}
