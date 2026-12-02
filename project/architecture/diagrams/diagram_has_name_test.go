package diagrams

import "testing"

func TestDiagramHasName(t *testing.T) {
	if !(Diagram{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
