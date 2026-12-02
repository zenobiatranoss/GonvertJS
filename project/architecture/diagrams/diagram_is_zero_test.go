package diagrams

import "testing"

func TestDiagramIsZero(t *testing.T) {
	if !(Diagram{}).IsZero() {
		t.Fatal("expected")
	}
}
