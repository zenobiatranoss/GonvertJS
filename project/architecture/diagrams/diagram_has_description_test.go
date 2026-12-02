package diagrams

import "testing"

func TestDiagramHasDescription(t *testing.T) {
	if !(Diagram{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
