package parser

import "testing"

func TestPositionLine(t *testing.T) {
	p := Position{Line: 4}
	if p.Line != 4 {
		t.Fatalf("%#v", p)
	}
}
