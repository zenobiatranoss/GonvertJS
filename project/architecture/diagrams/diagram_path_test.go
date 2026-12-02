package diagrams

import "testing"

func TestDiagramPath(t *testing.T) {
	d := Diagram{Path: "p"}
	if d.Path != "p" {
		t.Fatalf("%#v", d)
	}
}
