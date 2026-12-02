package diagrams

import "testing"

func TestFormats(t *testing.T) {
	got := Formats([]Diagram{{Format: "svg"}, {Format: "svg"}, {Format: "png"}})
	if len(got) != 2 {
		t.Fatalf("%#v", got)
	}
}
