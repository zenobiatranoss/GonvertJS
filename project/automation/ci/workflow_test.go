package ci

import "testing"

func TestWorkflow(t *testing.T) {
	w := Workflow{Name: "ci", Path: ".github/workflows/ci.yml"}
	if w.Name != "ci" {
		t.Fatalf("unexpected: %#v", w)
	}
}
