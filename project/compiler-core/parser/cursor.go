package parser

// Cursor tracks the current position while scanning source bytes.
type Cursor struct {
	Offset int
	Line   int
	Column int
}

// Advance moves the cursor forward by one rune width.
func (c *Cursor) Advance(width int, newline bool) {
	c.Offset += width
	if newline {
		c.Line++
		c.Column = 1
		return
	}
	c.Column++
}
