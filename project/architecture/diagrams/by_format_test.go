package diagrams

import "testing"

func TestByFormat(t *testing.T) {
	got := ByFormat([]Diagram{{Format: "svg"}, {Format: "png"}}, "svg")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
