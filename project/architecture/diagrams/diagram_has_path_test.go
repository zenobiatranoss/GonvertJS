package diagrams

import "testing"

func TestDiagramHasPath(t *testing.T) {
	if !(Diagram{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
