package parser

import "testing"

func TestCursorLine(t *testing.T) {
	c := Cursor{Line: 7}
	if c.Line != 7 {
		t.Fatalf("%#v", c)
	}
}
