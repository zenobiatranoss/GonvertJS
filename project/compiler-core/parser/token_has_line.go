package parser

// HasLine reports whether token has line.
func (t Token) HasLine() bool { return t.Line > 0 }
