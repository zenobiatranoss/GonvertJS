package diagrams

import "testing"

func TestDiagramFormat(t *testing.T) {
	d := Diagram{Format: "svg"}
	if d.Format != "svg" {
		t.Fatalf("%#v", d)
	}
}
