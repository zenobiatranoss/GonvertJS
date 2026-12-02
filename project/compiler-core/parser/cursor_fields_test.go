package parser

import "testing"

func TestCursorFields(t *testing.T) {
	c := Cursor{Offset: 1, Line: 2, Column: 3}
	if c.Line != 2 {
		t.Fatalf("%#v", c)
	}
}
