package parser

import "testing"

func TestCursorAdvance(t *testing.T) {
	var c Cursor
	c.Line = 1
	c.Column = 1
	c.Advance(1, false)
	if c.Offset != 1 || c.Line != 1 || c.Column != 2 {
		t.Fatalf("unexpected: %#v", c)
	}
	c.Advance(1, true)
	if c.Offset != 2 || c.Line != 2 || c.Column != 1 {
		t.Fatalf("unexpected: %#v", c)
	}
}
