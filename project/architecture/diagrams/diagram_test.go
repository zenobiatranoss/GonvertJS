package diagrams

import "testing"

func TestDiagram(t *testing.T) {
	d := Diagram{Name: "arch", Format: "svg", Path: "arch.svg"}
	if d.Name == "" {
		t.Fatalf("%#v", d)
	}
}
